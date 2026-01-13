package core

// import (
// 	"io"
// 	"log/slog"
// 	"testing"

// 	gomock "github.com/golang/mock/gomock"
// 	"github.com/stretchr/testify/assert"
// )

// func TestNewService(t *testing.T) {
// 	tests := []struct {
// 		name        string
// 		concurrency int
// 		wantErr     bool
// 	}{
// 		{
// 			name:        "Correct test",
// 			concurrency: 1,
// 			wantErr:     false,
// 		},
// 		{
// 			name:        "Concurrency limit error",
// 			concurrency: 0,
// 			wantErr:     true,
// 		},
// 	}

// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			ctrl := gomock.NewController(t)

// 			xkcdMock := NewMockXKCD(ctrl)
// 			dbMock := NewMockDB(ctrl)
// 			wordsMock := NewMockWords(ctrl)
// 			notifierMock := NewMockNotifier(ctrl)

// 			srv, err := NewService(&slog.Logger{}, dbMock, xkcdMock,
// 				wordsMock, tt.concurrency, notifierMock)

// 			if tt.wantErr {
// 				assert.Error(t, err)
// 			} else {
// 				assert.NoError(t, err)
// 				assert.NotNil(t, srv)
// 			}
// 		})
// 	}
// }

// func TestUpdate(t *testing.T) {
// 	tests := []struct {
// 		name      string
// 		mockSetup func(db *MockDB, words *MockWords, xkcd *MockXKCD, notifier *MockNotifier)

// 		wantErr bool
// 	}{
// 		{
// 			name: "Correct test",
// 			mockSetup: func(db *MockDB, words *MockWords, xkcd *MockXKCD, notifier *MockNotifier) {
// 				db.EXPECT().IDs(gomock.Any()).Return([]int{}, nil)
// 				db.EXPECT().Add(gomock.Any(), Comics{ID: 1, URL: "url1", Words: []string{"correct"}}).Return(nil)
// 				db.EXPECT().Add(gomock.Any(), Comics{ID: 2, URL: "url2", Words: []string{"correct", "test"}}).Return(nil)

// 				xkcd.EXPECT().LastID(gomock.Any()).Return(2, nil)
// 				xkcd.EXPECT().Get(gomock.Any(), 1).Return(XKCDInfo{ID: 1, URL: "url1", Description: "correct"}, nil)
// 				xkcd.EXPECT().Get(gomock.Any(), 2).Return(XKCDInfo{ID: 2, URL: "url2", Description: "correct test"}, nil)

// 				words.EXPECT().Norm(gomock.Any(), "correct").Return([]string{"correct"}, nil)
// 				words.EXPECT().Norm(gomock.Any(), "correct test").Return([]string{"correct", "test"}, nil)

// 				notifier.EXPECT().NotifyDbUpdated().Return(nil)
// 			},
// 			wantErr: false,
// 		},
// 		{
// 			name: "Some ids already exists",
// 			mockSetup: func(db *MockDB, words *MockWords, xkcd *MockXKCD, notifier *MockNotifier) {
// 				db.EXPECT().IDs(gomock.Any()).Return([]int{1}, nil)
// 				db.EXPECT().Add(gomock.Any(), Comics{ID: 2, URL: "url2", Words: []string{"correct", "test"}}).Return(nil)

// 				xkcd.EXPECT().LastID(gomock.Any()).Return(2, nil)
// 				xkcd.EXPECT().Get(gomock.Any(), 2).Return(XKCDInfo{ID: 2, URL: "url2", Description: "correct test"}, nil)

// 				words.EXPECT().Norm(gomock.Any(), "correct test").Return([]string{"correct", "test"}, nil)

// 				notifier.EXPECT().NotifyDbUpdated().Return(nil)
// 			},
// 			wantErr: false,
// 		},
// 		{
// 			name: "IDs error",
// 			mockSetup: func(db *MockDB, words *MockWords, xkcd *MockXKCD, notifier *MockNotifier) {
// 				db.EXPECT().IDs(gomock.Any()).Return(nil, assert.AnError)
// 			},
// 			wantErr: true,
// 		},
// 		{
// 			name: "LastID error",
// 			mockSetup: func(db *MockDB, words *MockWords, xkcd *MockXKCD, notifier *MockNotifier) {
// 				db.EXPECT().IDs(gomock.Any()).Return([]int{}, nil)
// 				xkcd.EXPECT().LastID(gomock.Any()).Return(0, assert.AnError)
// 			},
// 			wantErr: true,
// 		},
// 		{
// 			name: "Norm errror",
// 			mockSetup: func(db *MockDB, words *MockWords, xkcd *MockXKCD, notifier *MockNotifier) {
// 				db.EXPECT().IDs(gomock.Any()).Return([]int{}, nil)
// 				db.EXPECT().Add(gomock.Any(), Comics{ID: 2, URL: "url2", Words: []string{"correct", "test"}}).Return(nil)

// 				xkcd.EXPECT().LastID(gomock.Any()).Return(2, nil)
// 				xkcd.EXPECT().Get(gomock.Any(), 1).Return(XKCDInfo{ID: 1, URL: "url1", Description: "correct"}, nil)
// 				xkcd.EXPECT().Get(gomock.Any(), 2).Return(XKCDInfo{ID: 2, URL: "url2", Description: "correct test"}, nil)

// 				words.EXPECT().Norm(gomock.Any(), "correct").Return(nil, assert.AnError)
// 				words.EXPECT().Norm(gomock.Any(), "correct test").Return([]string{"correct", "test"}, nil)

// 				notifier.EXPECT().NotifyDbUpdated().Return(nil)
// 			},
// 			wantErr: true,
// 		},
// 		{
// 			name: "Add errror",
// 			mockSetup: func(db *MockDB, words *MockWords, xkcd *MockXKCD, notifier *MockNotifier) {
// 				db.EXPECT().IDs(gomock.Any()).Return([]int{}, nil)
// 				db.EXPECT().Add(gomock.Any(), Comics{ID: 1, URL: "url1", Words: []string{"correct"}}).Return(nil)
// 				db.EXPECT().Add(gomock.Any(), Comics{ID: 2, URL: "url2", Words: []string{"correct", "test"}}).Return(assert.AnError)

// 				xkcd.EXPECT().LastID(gomock.Any()).Return(2, nil)
// 				xkcd.EXPECT().Get(gomock.Any(), 1).Return(XKCDInfo{ID: 1, URL: "url1", Description: "correct"}, nil)
// 				xkcd.EXPECT().Get(gomock.Any(), 2).Return(XKCDInfo{ID: 2, URL: "url2", Description: "correct test"}, nil)

// 				words.EXPECT().Norm(gomock.Any(), "correct").Return([]string{"correct"}, nil)
// 				words.EXPECT().Norm(gomock.Any(), "correct test").Return([]string{"correct", "test"}, nil)

// 				notifier.EXPECT().NotifyDbUpdated().Return(nil)
// 			},
// 			wantErr: true,
// 		},
// 		{
// 			name: "notifier errror",
// 			mockSetup: func(db *MockDB, words *MockWords, xkcd *MockXKCD, notifier *MockNotifier) {
// 				db.EXPECT().IDs(gomock.Any()).Return([]int{}, nil)
// 				db.EXPECT().Add(gomock.Any(), Comics{ID: 1, URL: "url1", Words: []string{"correct"}}).Return(nil)
// 				db.EXPECT().Add(gomock.Any(), Comics{ID: 2, URL: "url2", Words: []string{"correct", "test"}}).Return(nil)

// 				xkcd.EXPECT().LastID(gomock.Any()).Return(2, nil)
// 				xkcd.EXPECT().Get(gomock.Any(), 1).Return(XKCDInfo{ID: 1, URL: "url1", Description: "correct"}, nil)
// 				xkcd.EXPECT().Get(gomock.Any(), 2).Return(XKCDInfo{ID: 2, URL: "url2", Description: "correct test"}, nil)

// 				words.EXPECT().Norm(gomock.Any(), "correct").Return([]string{"correct"}, nil)
// 				words.EXPECT().Norm(gomock.Any(), "correct test").Return([]string{"correct", "test"}, nil)

// 				notifier.EXPECT().NotifyDbUpdated().Return(assert.AnError)
// 			},
// 			wantErr: true,
// 		},
// 	}

// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			ctrl := gomock.NewController(t)

// 			db := NewMockDB(ctrl)
// 			words := NewMockWords(ctrl)
// 			xkcd := NewMockXKCD(ctrl)
// 			notifier := NewMockNotifier(ctrl)
// 			tt.mockSetup(db, words, xkcd, notifier)

// 			log := slog.New(slog.NewTextHandler(io.Discard, nil))
// 			srv, _ := NewService(log, db, xkcd, words, 2, notifier)

// 			err := srv.Update(t.Context())
// 			if tt.wantErr {
// 				assert.Error(t, err)
// 			} else {
// 				assert.NoError(t, err)
// 			}
// 		})
// 	}
// }

// func TestUpdateAlreadyLock(t *testing.T) {
// 	log := slog.New(slog.NewTextHandler(io.Discard, nil))
// 	srv := &Service{log: log}

// 	srv.lock.Lock()
// 	defer srv.lock.Unlock()

// 	err := srv.Update(t.Context())
// 	assert.ErrorIs(t, err, ErrAlreadyExists)
// }

// func TestStats(t *testing.T) {
// 	tests := []struct {
// 		name      string
// 		mockSetup func(db *MockDB, xkcd *MockXKCD)
// 		want      ServiceStats
// 		wantErr   bool
// 	}{
// 		{
// 			name: "Correct test",
// 			mockSetup: func(db *MockDB, xkcd *MockXKCD) {
// 				db.EXPECT().Stats(gomock.Any()).Return(DBStats{WordsTotal: 10, WordsUnique: 2, ComicsFetched: 2}, nil)
// 				xkcd.EXPECT().LastID(gomock.Any()).Return(2, nil)
// 			},
// 			want:    ServiceStats{DBStats: DBStats{WordsTotal: 10, WordsUnique: 2, ComicsFetched: 2}, ComicsTotal: 2},
// 			wantErr: false,
// 		},
// 		{
// 			name: "Stat error",
// 			mockSetup: func(db *MockDB, xkcd *MockXKCD) {
// 				db.EXPECT().Stats(gomock.Any()).Return(DBStats{}, assert.AnError)
// 			},
// 			wantErr: true,
// 		},
// 		{
// 			name: "LastID error",
// 			mockSetup: func(db *MockDB, xkcd *MockXKCD) {
// 				db.EXPECT().Stats(gomock.Any()).Return(DBStats{WordsTotal: 10, WordsUnique: 2, ComicsFetched: 2}, nil)
// 				xkcd.EXPECT().LastID(gomock.Any()).Return(0, assert.AnError)
// 			},
// 			wantErr: true,
// 		},
// 	}

// 	for _, tt := range tests {
// 		ctrl := gomock.NewController(t)

// 		db := NewMockDB(ctrl)
// 		words := NewMockWords(ctrl)
// 		xkcd := NewMockXKCD(ctrl)
// 		notifier := NewMockNotifier(ctrl)
// 		tt.mockSetup(db, xkcd)

// 		log := slog.New(slog.NewTextHandler(io.Discard, nil))
// 		srv, _ := NewService(log, db, xkcd, words, 2, notifier)

// 		stats, err := srv.Stats(t.Context())
// 		if tt.wantErr {
// 			assert.Error(t, err)
// 		} else {
// 			assert.NoError(t, err)
// 			assert.Equal(t, tt.want, stats)
// 		}
// 	}
// }

// func TestStatus(t *testing.T) {
// 	s := &Service{}

// 	stat := s.Status(t.Context())
// 	assert.Equal(t, StatusIdle, stat)

// 	s.inProgress.Store(true)
// 	stat = s.Status(t.Context())
// 	assert.Equal(t, StatusRunning, stat)
// }

// func TestDrop(t *testing.T) {
// 	tests := []struct {
// 		name      string
// 		mockSetup func(db *MockDB, notifier *MockNotifier)
// 		wantErr   bool
// 	}{
// 		{
// 			name: "Correct test",
// 			mockSetup: func(db *MockDB, notifier *MockNotifier) {
// 				db.EXPECT().Drop(gomock.Any()).Return(nil)
// 				notifier.EXPECT().NotifyDbCleaned().Return(nil)
// 			},
// 			wantErr: false,
// 		},
// 		{
// 			name: "DB Drop error",
// 			mockSetup: func(db *MockDB, _ *MockNotifier) {
// 				db.EXPECT().Drop(gomock.Any()).Return(assert.AnError)
// 			},
// 			wantErr: true,
// 		},
// 		{
// 			name: "Publish error",
// 			mockSetup: func(db *MockDB, notifier *MockNotifier) {
// 				db.EXPECT().Drop(gomock.Any()).Return(nil)
// 				notifier.EXPECT().NotifyDbCleaned().Return(assert.AnError)
// 			},
// 			wantErr: true,
// 		},
// 	}

// 	for _, tt := range tests {
// 		ctrl := gomock.NewController(t)

// 		db := NewMockDB(ctrl)
// 		words := NewMockWords(ctrl)
// 		xkcd := NewMockXKCD(ctrl)
// 		notifier := NewMockNotifier(ctrl)
// 		tt.mockSetup(db, notifier)

// 		log := slog.New(slog.NewTextHandler(io.Discard, nil))
// 		srv, _ := NewService(log, db, xkcd, words, 2, notifier)

// 		err := srv.Drop(t.Context())
// 		if tt.wantErr {
// 			assert.Error(t, err)
// 		} else {
// 			assert.NoError(t, err)
// 		}
// 	}
// }
