package qqbot

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

type privateDeliveryTransportFunc func(*http.Request) (*http.Response, error)

func (f privateDeliveryTransportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestPrivateDeliveryRechecksPolicyAfterTokenAcquisition(t *testing.T) {
	for _, revoke := range []string{"none", "disabled", "group", "identity", "authorization"} {
		t.Run(revoke, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer func() { require.NoError(t, mock.ExpectationsWereMet()); _ = db.Close() }()
			previous := DefaultConfig()
			previous.Enabled, previous.AppID, previous.AllowedGroups = true, "app", []string{"group"}
			current := previous
			switch revoke {
			case "disabled":
				current.Enabled = false
			case "group":
				current.AllowedGroups = nil
			case "identity":
				current.AppID = "replacement"
			case "authorization":
				current.GroupAdmins = []GroupAdmin{{AppID: "app", GroupID: "group", MemberID: "other"}}
			}
			expectRepairDeliverySnapshot(t, mock, current, 1)
			s := New(db, repairDeliveryFixtureEncryptor{}, true, nil)
			sent := 0
			s.http = &http.Client{Transport: privateDeliveryTransportFunc(func(r *http.Request) (*http.Response, error) {
				body := `{"access_token":"fixture","expires_in":7200}`
				if r.URL.Path != "/app/getAppAccessToken" {
					sent++
					require.Equal(t, "/v2/users/member/messages", r.URL.Path)
					body = `{"id":"private"}`
				}
				return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}, nil
			})}
			err = s.privateReply(context.Background(), previous, Job{AppID: "app", GroupID: "group", MemberID: "member", MessageID: "message", CreatedAt: time.Now()}, "private balance", 1)
			if revoke == "none" {
				require.NoError(t, err)
				require.Equal(t, 1, sent)
			} else {
				require.ErrorIs(t, err, ErrDisabled)
				require.Zero(t, sent)
			}
		})
	}
}

func TestPrivateDeliveryExpiredMessageNeverAcquiresToken(t *testing.T) {
	s := New(nil, nil, false, nil)
	s.http = &http.Client{Transport: privateDeliveryTransportFunc(func(*http.Request) (*http.Response, error) {
		t.Fatal("expired delivery attempted network access")
		return nil, nil
	})}
	_, err := s.authorizedPrivateDelivery(context.Background(), DefaultConfig(), Job{GroupID: "group", MemberID: "member", MessageID: "expired", CreatedAt: time.Now().Add(-passiveReplyWindow)}, "/v2/users/member/messages", nil)
	require.ErrorIs(t, err, errReplyWindow)
}
