//go:build integration

package repository

import (
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

func (s *UserRepoSuite) mustInsertUsageLog(userID int64, createdAt time.Time) {
	s.T().Helper()

	account := mustCreateAccount(s.T(), s.client, &service.Account{Name: "usage-log-account"})
	apiKey := mustCreateApiKey(s.T(), s.client, &service.APIKey{UserID: userID})

	_, err := integrationDB.ExecContext(
		s.ctx,
		`INSERT INTO usage_logs (user_id, api_key_id, account_id, model, input_tokens, output_tokens, total_cost, actual_cost, created_at)
		 VALUES ($1, $2, $3, 'gpt-test', 1, 1, 0.01, 0.01, $4)`,
		userID,
		apiKey.ID,
		account.ID,
		createdAt.UTC(),
	)
	s.Require().NoError(err)
}

func (s *UserRepoSuite) TestListWithFilters_SortByEmailAsc() {
	s.mustCreateUser(&service.User{Email: "z-last@example.com", Username: "z-user"})
	s.mustCreateUser(&service.User{Email: "a-first@example.com", Username: "a-user"})

	users, _, err := s.repo.ListWithFilters(s.ctx, pagination.PaginationParams{
		Page:      1,
		PageSize:  10,
		SortBy:    "email",
		SortOrder: "asc",
	}, service.UserListFilters{})
	s.Require().NoError(err)
	s.Require().Len(users, 2)
	s.Require().Equal("a-first@example.com", users[0].Email)
	s.Require().Equal("z-last@example.com", users[1].Email)
}

func (s *UserRepoSuite) TestList_DefaultSortByNewestFirst() {
	first := s.mustCreateUser(&service.User{Email: "first@example.com"})
	second := s.mustCreateUser(&service.User{Email: "second@example.com"})

	users, _, err := s.repo.List(s.ctx, pagination.PaginationParams{Page: 1, PageSize: 10})
	s.Require().NoError(err)
	s.Require().Len(users, 2)
	s.Require().Equal(second.ID, users[0].ID)
	s.Require().Equal(first.ID, users[1].ID)
}

func (s *UserRepoSuite) TestCreateAndRead_PreservesSignupSourceAndActivityTimestamps() {
	lastLoginAt := time.Now().Add(-2 * time.Hour).UTC().Truncate(time.Microsecond)
	lastActiveAt := time.Now().Add(-30 * time.Minute).UTC().Truncate(time.Microsecond)

	created := s.mustCreateUser(&service.User{
		Email:        "identity-meta@example.com",
		SignupSource: "linuxdo",
		LastLoginAt:  &lastLoginAt,
		LastActiveAt: &lastActiveAt,
	})

	got, err := s.repo.GetByID(s.ctx, created.ID)
	s.Require().NoError(err)
	s.Require().Equal("linuxdo", got.SignupSource)
	s.Require().NotNil(got.LastLoginAt)
	s.Require().NotNil(got.LastActiveAt)
	s.Require().True(got.LastLoginAt.Equal(lastLoginAt))
	s.Require().True(got.LastActiveAt.Equal(lastActiveAt))
}

func (s *UserRepoSuite) TestUpdate_PersistsSignupSourceAndActivityTimestamps() {
	created := s.mustCreateUser(&service.User{Email: "identity-update@example.com"})
	lastLoginAt := time.Now().Add(-90 * time.Minute).UTC().Truncate(time.Microsecond)
	lastActiveAt := time.Now().Add(-15 * time.Minute).UTC().Truncate(time.Microsecond)

	created.SignupSource = "oidc"
	created.LastLoginAt = &lastLoginAt
	created.LastActiveAt = &lastActiveAt

	s.Require().NoError(s.repo.Update(s.ctx, created, service.UserUpdateFields{SignupSource: true, LastLoginAt: true, LastActiveAt: true}))

	got, err := s.repo.GetByID(s.ctx, created.ID)
	s.Require().NoError(err)
	s.Require().Equal("oidc", got.SignupSource)
	s.Require().NotNil(got.LastLoginAt)
	s.Require().NotNil(got.LastActiveAt)
	s.Require().True(got.LastLoginAt.Equal(lastLoginAt))
	s.Require().True(got.LastActiveAt.Equal(lastActiveAt))
}

func (s *UserRepoSuite) TestListWithFilters_SortByLastActiveAtAsc() {
	earlier := time.Now().Add(-3 * time.Hour).UTC().Truncate(time.Microsecond)
	later := time.Now().Add(-45 * time.Minute).UTC().Truncate(time.Microsecond)

	s.mustCreateUser(&service.User{Email: "nil-active@example.com"})
	s.mustCreateUser(&service.User{Email: "later-active@example.com", LastActiveAt: &later})
	s.mustCreateUser(&service.User{Email: "earlier-active@example.com", LastActiveAt: &earlier})

	users, _, err := s.repo.ListWithFilters(s.ctx, pagination.PaginationParams{
		Page:      1,
		PageSize:  10,
		SortBy:    "last_active_at",
		SortOrder: "asc",
	}, service.UserListFilters{})
	s.Require().NoError(err)
	s.Require().Len(users, 3)
	s.Require().Equal("earlier-active@example.com", users[0].Email)
	s.Require().Equal("later-active@example.com", users[1].Email)
	s.Require().Equal("nil-active@example.com", users[2].Email)
}

func (s *UserRepoSuite) TestGetLatestUsedAtByUserIDs_UsesUsageLogs() {
	older := time.Now().Add(-90 * 24 * time.Hour).UTC().Truncate(time.Second)
	newer := time.Now().Add(-90 * time.Minute).UTC().Truncate(time.Second)

	userWithUsage := s.mustCreateUser(&service.User{Email: "usage-source@example.com"})
	userWithoutUsage := s.mustCreateUser(&service.User{Email: "usage-missing@example.com"})
	s.mustInsertUsageLog(userWithUsage.ID, newer)
	s.mustInsertUsageLog(userWithUsage.ID, older)
	historicalUser := s.mustCreateUser(&service.User{Email: "historical@example.com"})
	s.mustInsertUsageLog(historicalUser.ID, older)

	got, err := s.repo.GetLatestUsedAtByUserIDs(s.ctx, []int64{userWithUsage.ID, userWithoutUsage.ID, historicalUser.ID, userWithUsage.ID})
	s.Require().NoError(err)
	s.Require().Contains(got, userWithUsage.ID)
	s.Require().NotContains(got, userWithoutUsage.ID)
	s.Require().NotNil(got[userWithUsage.ID])
	s.Require().True(got[userWithUsage.ID].Equal(newer))
	s.Require().Len(got, 2)
	s.Require().True(got[historicalUser.ID].Equal(older))

	empty, err := s.repo.GetLatestUsedAtByUserIDs(s.ctx, nil)
	s.Require().NoError(err)
	s.Require().Empty(empty)
}

// The latest usage lookup must return each user's newest row even when older
// rows are inserted after it and must never widen the result set with users
// that have no usage history.
func (s *UserRepoSuite) TestGetLatestUsedAtByUserIDs_PicksLatestPerUserRegardlessOfInsertOrder() {
	oldest := time.Now().Add(-48 * time.Hour).UTC().Truncate(time.Second)
	middle := time.Now().Add(-24 * time.Hour).UTC().Truncate(time.Second)
	newest := time.Now().Add(-time.Hour).UTC().Truncate(time.Second)

	userA := s.mustCreateUser(&service.User{Email: "latest-a@example.com"})
	userB := s.mustCreateUser(&service.User{Email: "latest-b@example.com"})
	userWithoutUsage := s.mustCreateUser(&service.User{Email: "latest-none@example.com"})

	// Insert A out of chronological order, then B with a single row.
	s.mustInsertUsageLog(userA.ID, middle)
	s.mustInsertUsageLog(userA.ID, newest)
	s.mustInsertUsageLog(userA.ID, oldest)
	s.mustInsertUsageLog(userB.ID, oldest)

	got, err := s.repo.GetLatestUsedAtByUserIDs(s.ctx, []int64{userA.ID, userB.ID, userWithoutUsage.ID})
	s.Require().NoError(err)
	s.Require().Len(got, 2)
	s.Require().Contains(got, userA.ID)
	s.Require().Contains(got, userB.ID)
	s.Require().NotContains(got, userWithoutUsage.ID)
	s.Require().True(got[userA.ID].Equal(newest))
	s.Require().True(got[userB.ID].Equal(oldest))

	single, err := s.repo.GetLatestUsedAtByUserID(s.ctx, userA.ID)
	s.Require().NoError(err)
	s.Require().NotNil(single)
	s.Require().True(single.Equal(newest))
}

func (s *UserRepoSuite) TestGetLatestUsedAtByUserIDs_EmptyInputReturnsEmptyMap() {
	got, err := s.repo.GetLatestUsedAtByUserIDs(s.ctx, nil)
	s.Require().NoError(err)
	s.Require().NotNil(got)
	s.Require().Empty(got)

	got, err = s.repo.GetLatestUsedAtByUserIDs(s.ctx, []int64{})
	s.Require().NoError(err)
	s.Require().NotNil(got)
	s.Require().Empty(got)
}

func (s *UserRepoSuite) TestListWithFilters_SortByLastUsedAtDesc_UsesUsageLogsNotLastActiveAt() {
	lastUsedOlder := time.Now().Add(-6 * time.Hour).UTC().Truncate(time.Second)
	lastUsedNewer := time.Now().Add(-2 * time.Hour).UTC().Truncate(time.Second)
	lastActiveVeryRecent := time.Now().Add(-10 * time.Minute).UTC().Truncate(time.Second)

	nilUsage := s.mustCreateUser(&service.User{Email: "nil-last-used@example.com"})
	wrongSource := s.mustCreateUser(&service.User{
		Email:        "active-not-usage@example.com",
		LastActiveAt: &lastActiveVeryRecent,
	})
	rightSource := s.mustCreateUser(&service.User{Email: "usage-wins@example.com"})

	s.mustInsertUsageLog(wrongSource.ID, lastUsedOlder)
	s.mustInsertUsageLog(rightSource.ID, lastUsedNewer)

	users, _, err := s.repo.ListWithFilters(s.ctx, pagination.PaginationParams{
		Page:      1,
		PageSize:  10,
		SortBy:    "last_used_at",
		SortOrder: "desc",
	}, service.UserListFilters{})
	s.Require().NoError(err)
	s.Require().Len(users, 3)
	s.Require().Equal(rightSource.ID, users[0].ID)
	s.Require().Equal(wrongSource.ID, users[1].ID)
	s.Require().Equal(nilUsage.ID, users[2].ID)
}

func (s *UserRepoSuite) TestListWithFilters_LastUsedAtStablePagination() {
	latest := time.Now().Add(-time.Hour).UTC().Truncate(time.Second)
	noUsage := s.mustCreateUser(&service.User{Email: "no-usage@example.com"})
	first := s.mustCreateUser(&service.User{Email: "first-tie@example.com"})
	second := s.mustCreateUser(&service.User{Email: "second-tie@example.com"})
	s.mustInsertUsageLog(first.ID, latest)
	s.mustInsertUsageLog(first.ID, latest.Add(-90*24*time.Hour))
	s.mustInsertUsageLog(second.ID, latest)

	for _, tc := range []struct {
		order string
		ids   []int64
	}{
		{order: "asc", ids: []int64{noUsage.ID, first.ID, second.ID}},
		{order: "desc", ids: []int64{second.ID, first.ID, noUsage.ID}},
	} {
		for i, id := range tc.ids {
			users, _, err := s.repo.ListWithFilters(s.ctx, pagination.PaginationParams{
				Page: i + 1, PageSize: 1, SortBy: "last_used_at", SortOrder: tc.order,
			}, service.UserListFilters{})
			s.Require().NoError(err)
			s.Require().Len(users, 1)
			s.Require().Equal(id, users[0].ID, "order=%s page=%d", tc.order, i+1)
		}
	}
}

func TestUserRepoSortSuiteSmoke(_ *testing.T) {}
