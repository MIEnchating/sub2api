package qqbot

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"image"
	"image/png"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

type PetProfile struct {
	Name        string `json:"name"`
	Alias       string `json:"alias"`
	Body        string `json:"body"`
	Appearance  string `json:"appearance"`
	Personality string `json:"personality"`
	Food        string `json:"food"`
	Fit         PetFit `json:"fit"`
}

type PetAdminView struct {
	Profile   PetProfile `json:"profile"`
	PreviewID string     `json:"preview_id"`
	Adopted   bool       `json:"adopted"`
	Image     []byte     `json:"image"`
	Overlay   []byte     `json:"overlay,omitempty"`
	Cues      []string   `json:"cues,omitempty"`
}

var petNamePattern = regexp.MustCompile(`^[\p{L}\p{N}]{2,12}$`)

func (p PetProfile) validate(c Config) error {
	if p.Name == "" {
		return errors.New("请填写群宠名字")
	}
	for _, name := range []string{p.Name, p.Alias} {
		if name == "" {
			continue
		}
		if !petNamePattern.MatchString(name) {
			return errors.New("名字和昵称须为 2～12 个汉字、字母或数字")
		}
		if cmd, _ := command(name, c.CustomCommands...); cmd != "" {
			return errors.New("群宠称呼与机器人指令重复")
		}
	}
	if p.Body != "character" && p.Body != "animal" {
		return errors.New("请选择卡通人物或直立小动物")
	}
	if strings.TrimSpace(p.Appearance) == "" || utf8.RuneCountInString(p.Appearance) > 400 || utf8.RuneCountInString(p.Personality) > 80 || utf8.RuneCountInString(p.Food) > 20 {
		return errors.New("请填写 1～400 字的外观、最多 80 字的性格和最多 20 字的喜爱食物")
	}
	return nil
}

func petScope(c Config, app string, sandbox bool, group string) error {
	if app == "" || c.AppID != app || c.Sandbox != sandbox || !c.allows(group) {
		return errors.New("请选择当前机器人已保存的允许群")
	}
	return nil
}

func (s *Service) AdminPet(ctx context.Context, app string, sandbox bool, group string) (*PetAdminView, error) {
	c, err := s.Config(ctx)
	if err != nil {
		return nil, err
	}
	if err = petScope(c, app, sandbox, group); err != nil {
		return nil, err
	}
	v := PetAdminView{}
	var profile, base, raw []byte
	err = s.db.QueryRowContext(ctx, `SELECT preview_id,adopted,profile,portrait,state FROM qq_bot_group_pets WHERE app_id=$1 AND sandbox=$2 AND group_id=$3`, app, sandbox, group).Scan(&v.PreviewID, &v.Adopted, &profile, &base, &raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(profile, &v.Profile); err != nil {
		return nil, err
	}
	var state petState
	if err = json.Unmarshal(raw, &state); err != nil {
		return nil, err
	}
	v.Image = base
	if v.Adopted {
		for _, trick := range state.Tricks {
			v.Cues = append(v.Cues, trick.Cue)
		}
		v.Image, err = petPortrait(base, state.Outfit, v.Profile.Fit)
	} else {
		layer, e := petLayers(map[string]string{"上衣": "红色卫衣", "裤子": "牛仔裤", "鞋子": "白球鞋"})
		if e != nil {
			return nil, e
		}
		var buf bytes.Buffer
		err = png.Encode(&buf, layer)
		v.Overlay = buf.Bytes()
	}
	return &v, err
}

// Reserve a short lease for an uploaded portrait. No model call or image quota is used.
func (s *Service) reservePetPreview(ctx context.Context, app string, sandbox bool, group, previous, token string, p PetProfile) (Config, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Config{}, err
	}
	defer func() { _ = tx.Rollback() }()
	c, err := s.lockConfig(ctx, tx)
	if err != nil {
		return c, err
	}
	if err = petScope(c, app, sandbox, group); err != nil {
		return c, err
	}
	if err = p.validate(c); err != nil {
		return c, err
	}
	result, err := tx.ExecContext(ctx, `INSERT INTO qq_bot_pet_preview_leases(app_id,sandbox,group_id,token) VALUES($1,$2,$3,$4)
	ON CONFLICT(app_id,sandbox,group_id) DO UPDATE SET token=EXCLUDED.token,started_at=NOW()
	WHERE qq_bot_pet_preview_leases.started_at<NOW()-INTERVAL '5 minutes'`, app, sandbox, group, token)
	if err != nil {
		return c, err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return c, err
	}
	if n == 0 {
		return c, errors.New("本群已有形象正在更新，请稍后刷新")
	}
	var version string
	var adopted bool
	err = tx.QueryRowContext(ctx, `SELECT preview_id,adopted FROM qq_bot_group_pets WHERE app_id=$1 AND sandbox=$2 AND group_id=$3`, app, sandbox, group).Scan(&version, &adopted)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return c, err
	}
	if adopted || version != previous {
		return c, errors.New("本群领养状态已变更，请刷新")
	}
	return c, tx.Commit()
}

func (s *Service) PreviewPet(ctx context.Context, app string, sandbox bool, group, previous string, p PetProfile, input []byte) (*PetAdminView, error) {
	portrait, err := normalizePetPortrait(input)
	if err != nil {
		return nil, err
	}
	token := randomID()
	_, err = s.reservePetPreview(ctx, app, sandbox, group, previous, token, p)
	if err != nil {
		return nil, err
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_, _ = s.db.ExecContext(cleanup, `DELETE FROM qq_bot_pet_preview_leases WHERE app_id=$1 AND sandbox=$2 AND group_id=$3 AND token=$4`, app, sandbox, group, token)
	}()
	p.Fit = PetFit{Scale: 100}
	raw, err := json.Marshal(p)
	if err != nil {
		return nil, err
	}
	result, err := s.db.ExecContext(ctx, `INSERT INTO qq_bot_group_pets(app_id,sandbox,group_id,preview_id,profile,portrait)
	SELECT $1,$2,$3,$4,$5,$6 WHERE EXISTS(SELECT 1 FROM qq_bot_pet_preview_leases WHERE app_id=$1 AND sandbox=$2 AND group_id=$3 AND token=$4)
	ON CONFLICT(app_id,sandbox,group_id) DO UPDATE SET preview_id=EXCLUDED.preview_id,profile=EXCLUDED.profile,portrait=EXCLUDED.portrait
	WHERE NOT qq_bot_group_pets.adopted AND qq_bot_group_pets.preview_id=$7`, app, sandbox, group, token, string(raw), portrait, previous)
	if err != nil {
		return nil, err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, errors.New("预览已被另一位管理员更新，请刷新")
	}
	return s.AdminPet(ctx, app, sandbox, group)
}

func (s *Service) AdoptPet(ctx context.Context, app string, sandbox bool, group, version string, profile PetProfile, fit PetFit) (*PetAdminView, error) {
	if !fit.valid() || version == "" {
		return nil, errors.New("请先上传形象并检查试穿预览")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	c, err := s.lockConfig(ctx, tx)
	if err != nil {
		return nil, err
	}
	if err = petScope(c, app, sandbox, group); err != nil {
		return nil, err
	}
	if err = profile.validate(c); err != nil {
		return nil, err
	}
	profile.Fit = fit
	profileJSON, err := json.Marshal(profile)
	if err != nil {
		return nil, err
	}
	state, err := json.Marshal(newPetState(time.Now()))
	if err != nil {
		return nil, err
	}
	res, err := tx.ExecContext(ctx, `UPDATE qq_bot_group_pets SET adopted=true,state=$5,profile=$6::jsonb
	WHERE app_id=$1 AND sandbox=$2 AND group_id=$3 AND preview_id=$4 AND NOT adopted AND profile->>'appearance'=$7 AND profile->>'body'=$8`, app, sandbox, group, version, string(state), string(profileJSON), profile.Appearance, profile.Body)
	if err != nil {
		return nil, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	if n != 1 {
		return nil, errors.New("预览已变更或本群已领养，请刷新")
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return s.AdminPet(ctx, app, sandbox, group)
}

func (s *Service) ForgetPetCue(ctx context.Context, app string, sandbox bool, group, cue string) (*PetAdminView, error) {
	if !petNamePattern.MatchString(cue) {
		return nil, errors.New("请选择已有群宠口令")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	c, err := s.lockConfig(ctx, tx)
	if err != nil {
		return nil, err
	}
	if err = petScope(c, app, sandbox, group); err != nil {
		return nil, err
	}
	// Update just the trick list. PostgreSQL takes the same pet row lock used
	// for care actions and rechecks the current state on concurrent updates.
	_, err = tx.ExecContext(ctx, `UPDATE qq_bot_group_pets SET state=jsonb_set(state,'{Tricks}',
		COALESCE((SELECT jsonb_agg(t ORDER BY ordinal) FROM jsonb_array_elements(state->'Tricks') WITH ORDINALITY AS tricks(t,ordinal) WHERE t->>'Cue'<>$4),'[]'::jsonb))
		WHERE app_id=$1 AND sandbox=$2 AND group_id=$3 AND adopted AND jsonb_typeof(state->'Tricks')='array'`, app, sandbox, group, cue)
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return s.AdminPet(ctx, app, sandbox, group)
}

func normalizePetPortrait(input []byte) ([]byte, error) {
	if len(input) == 0 || len(input) > 4<<20 {
		return nil, errors.New("请上传不超过 4 MiB 的 PNG 或 JPEG 形象")
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(input))
	if err != nil || (format != "png" && format != "jpeg") || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 4096 || cfg.Height > 4096 || int64(cfg.Width)*int64(cfg.Height) > 16000000 {
		return nil, errors.New("形象必须是有效的 PNG 或 JPEG，边长不超过 4096 像素且总像素不超过 1600 万")
	}
	return petPortrait(input, nil, PetFit{Scale: 100})
}
