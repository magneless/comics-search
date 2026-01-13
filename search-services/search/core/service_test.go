package core

import (
	"io"
	"log/slog"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewService(t *testing.T) {
	ctrl := gomock.NewController(t)

	words := NewMockWords(ctrl)
	db := NewMockDB(ctrl)

	srv, err := NewService(&slog.Logger{}, db, words)
	assert.NoError(t, err)
	require.NotNil(t, srv)
}

func TestFetch(t *testing.T) {
	tests := []struct {
		name      string
		scores    map[int]int
		limit     int
		mockSetup func(db *MockDB)
		want      []Comics
		wantErr   bool
	}{
		{
			name:   "Correct test",
			scores: map[int]int{1: 2, 2: 10},
			limit:  2,
			mockSetup: func(db *MockDB) {
				db.EXPECT().Get(gomock.Any(), 2).Return(Comics{ID: 2}, nil)
				db.EXPECT().Get(gomock.Any(), 1).Return(Comics{ID: 1}, nil)
			},
			want: []Comics{
				{ID: 2, Score: 10},
				{ID: 1, Score: 2},
			},
			wantErr: false,
		},
		{
			name:   "Limit works",
			scores: map[int]int{1: 10, 2: 20, 3: 30},
			limit:  1,
			mockSetup: func(db *MockDB) {
				db.EXPECT().Get(gomock.Any(), 3).Return(Comics{ID: 3}, nil)
			},
			want: []Comics{
				{ID: 3, Score: 30},
			},
			wantErr: false,
		},
		{
			name:   "Limit more than len(scores)",
			scores: map[int]int{1: 1},
			limit:  10,
			mockSetup: func(db *MockDB) {
				db.EXPECT().Get(gomock.Any(), 1).Return(Comics{ID: 1}, nil)
			},
			want: []Comics{
				{ID: 1, Score: 1},
			},
			wantErr: false,
		},
		{
			name:   "DB Error handling",
			scores: map[int]int{1: 10},
			limit:  1,
			mockSetup: func(db *MockDB) {
				db.EXPECT().Get(gomock.Any(), 1).Return(Comics{}, assert.AnError)
			},
			want:    nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)

			dbMock := NewMockDB(ctrl)
			wordsMock := NewMockWords(ctrl)

			if tt.mockSetup != nil {
				tt.mockSetup(dbMock)
			}

			log := slog.New(slog.NewTextHandler(io.Discard, nil))
			srv, _ := NewService(log, dbMock, wordsMock)

			comics, err := srv.fetch(t.Context(), tt.scores, tt.limit)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, comics)
			}
		})
	}
}

func TestSearch(t *testing.T) {
	tests := []struct {
		name      string
		phrase    string
		limit     int
		mockSetup func(words *MockWords, db *MockDB)
		want      []Comics
		wantErr   bool
	}{
		{
			name:   "Correct test",
			phrase: "correct test",
			limit:  2,
			mockSetup: func(words *MockWords, db *MockDB) {
				words.EXPECT().Norm(gomock.Any(), "correct test").Return([]string{"correct", "test"}, nil)
				db.EXPECT().Search(gomock.Any(), "correct").Return([]int{1}, nil)
				db.EXPECT().Search(gomock.Any(), "test").Return([]int{1, 2}, nil)
				db.EXPECT().Get(gomock.Any(), 1).Return(Comics{ID: 1}, nil)
				db.EXPECT().Get(gomock.Any(), 2).Return(Comics{ID: 2}, nil)
			},
			want: []Comics{
				{ID: 1, Score: 2},
				{ID: 2, Score: 1},
			},
			wantErr: false,
		},
		{
			name:   "Words norm error",
			phrase: "",
			limit:  1,
			mockSetup: func(words *MockWords, _ *MockDB) {
				words.EXPECT().Norm(gomock.Any(), "").Return(nil, assert.AnError)
			},
			want:    nil,
			wantErr: true,
		},
		{
			name:   "Search error",
			phrase: "error",
			limit:  2,
			mockSetup: func(words *MockWords, db *MockDB) {
				words.EXPECT().Norm(gomock.Any(), "error").Return([]string{"error"}, nil)
				db.EXPECT().Search(gomock.Any(), "error").Return(nil, assert.AnError)
			},
			want:    nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)

			dbMock := NewMockDB(ctrl)
			wordsMock := NewMockWords(ctrl)

			if tt.mockSetup != nil {
				tt.mockSetup(wordsMock, dbMock)
			}

			log := slog.New(slog.NewTextHandler(io.Discard, nil))
			srv, _ := NewService(log, dbMock, wordsMock)

			comics, err := srv.Search(t.Context(), tt.phrase, tt.limit)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, comics)
			}
		})
	}
}

func TestSearchIndex(t *testing.T) {
	tests := []struct {
		name      string
		phrase    string
		limit     int
		mockSetup func(words *MockWords, db *MockDB)
		ids       []int
		keywords  [][]string
		want      []Comics
		wantErr   bool
	}{
		{
			name:   "Correct test",
			phrase: "correct test",
			limit:  2,
			mockSetup: func(words *MockWords, db *MockDB) {
				words.EXPECT().Norm(gomock.Any(), "correct test").Return([]string{"correct", "test"}, nil)
				db.EXPECT().Get(gomock.Any(), 1).Return(Comics{ID: 1}, nil)
				db.EXPECT().Get(gomock.Any(), 2).Return(Comics{ID: 2}, nil)
			},
			ids:      []int{1, 2},
			keywords: [][]string{{"correct", "test"}, {"test"}},
			want: []Comics{
				{ID: 1, Score: 2},
				{ID: 2, Score: 1},
			},
			wantErr: false,
		},
		{
			name:   "Words norm error",
			phrase: "",
			limit:  1,
			mockSetup: func(words *MockWords, _ *MockDB) {
				words.EXPECT().Norm(gomock.Any(), "").Return(nil, assert.AnError)
			},
			want:    nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)

			dbMock := NewMockDB(ctrl)
			wordsMock := NewMockWords(ctrl)
			tt.mockSetup(wordsMock, dbMock)

			log := slog.New(slog.NewTextHandler(io.Discard, nil))
			srv, _ := NewService(log, dbMock, wordsMock)
			for i := range len(tt.ids) {
				srv.index.Put(tt.ids[i], tt.keywords[i])
			}

			comics, err := srv.SearchIndex(t.Context(), tt.phrase, tt.limit)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, comics)
			}
		})
	}
}

func TestBuildIndex(t *testing.T) {
	tests := []struct {
		name      string
		mockSetup func(*MockDB)
		want      map[string][]int
		wantErr   bool
	}{
		{
			name: "Correct test",
			mockSetup: func(db *MockDB) {
				db.EXPECT().LastID(gomock.Any()).Return(2, nil)
				db.EXPECT().Get(gomock.Any(), 1).Return(
					Comics{ID: 1, Keywords: []string{"correct"}}, nil,
				)
				db.EXPECT().Get(gomock.Any(), 2).Return(
					Comics{ID: 2, Keywords: []string{"correct", "test"}}, nil,
				)
			},
			want: map[string][]int{
				"correct": {1, 2},
				"test":    {2},
			},
			wantErr: false,
		},
		{
			name: "DB LastID error",
			mockSetup: func(db *MockDB) {
				db.EXPECT().LastID(gomock.Any()).Return(0, assert.AnError)
			},
			wantErr: true,
		},
		{
			name: "DB Get ErrNotFound",
			mockSetup: func(db *MockDB) {
				db.EXPECT().LastID(gomock.Any()).Return(2, nil)
				db.EXPECT().Get(gomock.Any(), 1).Return(
					Comics{}, ErrNotFound,
				)
				db.EXPECT().Get(gomock.Any(), 2).Return(
					Comics{ID: 2, Keywords: []string{"correct", "test"}}, nil,
				)
			},
			want: map[string][]int{
				"correct": {2},
				"test":    {2},
			},
			wantErr: false,
		},
		{
			name: "DB Get error",
			mockSetup: func(db *MockDB) {
				db.EXPECT().LastID(gomock.Any()).Return(2, nil)
				db.EXPECT().Get(gomock.Any(), 1).Return(
					Comics{}, assert.AnError,
				)
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)

			wordsMock := NewMockWords(ctrl)
			dbMock := NewMockDB(ctrl)
			tt.mockSetup(dbMock)

			log := slog.New(slog.NewTextHandler(io.Discard, nil))
			srv, _ := NewService(log, dbMock, wordsMock)

			err := srv.BuildIndex(t.Context())
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, srv.index.index)
			}
		})
	}
}
