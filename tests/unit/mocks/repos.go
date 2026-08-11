package mocks

import (
	"context"
	"sync"

	"meet-helper/internal/domain"
)

type MockMeetingRepo struct {
	mu       *sync.Mutex
	Meetings map[int64]*domain.Meeting
	nextID   int64
}

func NewMockMeetingRepo() *MockMeetingRepo {
	return &MockMeetingRepo{mu: &sync.Mutex{}, Meetings: make(map[int64]*domain.Meeting), nextID: 1}
}

func NewMockMeetingRepoWithMap(m map[int64]*domain.Meeting, mu *sync.Mutex) *MockMeetingRepo {
	return &MockMeetingRepo{mu: mu, Meetings: m, nextID: 1}
}

func (m *MockMeetingRepo) Create(ctx context.Context, mt *domain.Meeting) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	mt.ID = m.nextID
	m.nextID++
	m.Meetings[mt.ID] = mt
	return mt.ID, nil
}

func (m *MockMeetingRepo) GetByID(ctx context.Context, id int64) (*domain.Meeting, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if mt, ok := m.Meetings[id]; ok {
		cp := *mt
		return &cp, nil
	}
	return nil, domain.ErrNotFound
}

func (m *MockMeetingRepo) ListByUser(ctx context.Context, userID int64) ([]domain.Meeting, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var list []domain.Meeting
	for _, mt := range m.Meetings {
		if mt.UserID == userID {
			list = append(list, *mt)
		}
	}
	return list, nil
}

func (m *MockMeetingRepo) FindByKeyword(ctx context.Context, userID int64, kw string) ([]domain.Meeting, error) {
	return m.ListByUser(ctx, userID)
}

func (m *MockMeetingRepo) UpdateStatus(ctx context.Context, id int64, status string, errMsg *string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if mt, ok := m.Meetings[id]; ok {
		mt.Status = status
		if errMsg != nil {
			mt.ErrorMessage = *errMsg
		}
		return nil
	}
	return domain.ErrNotFound
}

func (m *MockMeetingRepo) Delete(ctx context.Context, userID, id int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if mt, ok := m.Meetings[id]; ok && mt.UserID == userID {
		delete(m.Meetings, id)
		return nil
	}
	return domain.ErrNotFound
}

type MockTaskRepo struct {
	mu        *sync.Mutex
	Tasks     map[int64]*domain.ProcessingTask
	Meetings  map[int64]*domain.Meeting
	Transcs   map[int64]*domain.Transcription
	Summaries map[int64]*domain.Summary
	nextID    int64
}

func NewMockTaskRepo() *MockTaskRepo {
	return &MockTaskRepo{
		mu:        &sync.Mutex{},
		Tasks:     make(map[int64]*domain.ProcessingTask),
		Meetings:  make(map[int64]*domain.Meeting),
		Transcs:   make(map[int64]*domain.Transcription),
		Summaries: make(map[int64]*domain.Summary),
		nextID:    1,
	}
}

func NewMockTaskRepoWithMap(m map[int64]*domain.Meeting, mu *sync.Mutex) *MockTaskRepo {
	return &MockTaskRepo{
		mu:        mu,
		Tasks:     make(map[int64]*domain.ProcessingTask),
		Meetings:  m,
		Transcs:   make(map[int64]*domain.Transcription),
		Summaries: make(map[int64]*domain.Summary),
		nextID:    1,
	}
}

func (m *MockTaskRepo) Create(ctx context.Context, t *domain.ProcessingTask) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	t.ID = m.nextID
	m.nextID++
	m.Tasks[t.MeetingID] = t
	return t.ID, nil
}

func (m *MockTaskRepo) CreateWithMeeting(ctx context.Context, mt *domain.Meeting, t *domain.ProcessingTask) (int64, int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	meetingID := m.nextID
	mt.ID = meetingID
	m.Meetings[meetingID] = mt
	m.nextID++
	t.MeetingID = meetingID
	t.ID = m.nextID
	m.Tasks[meetingID] = t
	m.nextID++
	return meetingID, t.ID, nil
}

func (m *MockTaskRepo) GetByMeetingID(ctx context.Context, mid int64) (*domain.ProcessingTask, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if t, ok := m.Tasks[mid]; ok {
		cp := *t
		return &cp, nil
	}
	return nil, domain.ErrNotFound
}

func (m *MockTaskRepo) UpdateStatus(ctx context.Context, mid int64, status string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if t, ok := m.Tasks[mid]; ok {
		t.Status = status
		return nil
	}
	return domain.ErrNotFound
}

func (m *MockTaskRepo) ListPending(ctx context.Context) ([]domain.ProcessingTask, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var list []domain.ProcessingTask
	for _, t := range m.Tasks {
		if t.Status == string(domain.StatusCreated) || t.Status == string(domain.StatusProcessing) || t.Status == string(domain.StatusTranscribed) || t.Status == string(domain.StatusSummarized) {
			list = append(list, *t)
		}
	}
	return list, nil
}

func (m *MockTaskRepo) GetTranscription(ctx context.Context, mid int64) (*domain.Transcription, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if t, ok := m.Transcs[mid]; ok {
		return t, nil
	}
	return nil, domain.ErrNotFound
}

func (m *MockTaskRepo) GetSummary(ctx context.Context, mid int64) (*domain.Summary, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s, ok := m.Summaries[mid]; ok {
		return s, nil
	}
	return nil, domain.ErrNotFound
}

func (m *MockTaskRepo) GetMeetingByID(ctx context.Context, mid int64) (*domain.Meeting, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if mt, ok := m.Meetings[mid]; ok {
		cp := *mt
		return &cp, nil
	}
	return nil, domain.ErrNotFound
}

func (m *MockTaskRepo) UpdateMeetingStatus(ctx context.Context, mid int64, status string, errMsg *string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if mt, ok := m.Meetings[mid]; ok {
		mt.Status = status
		if errMsg != nil {
			mt.ErrorMessage = *errMsg
		}
		return nil
	}
	return domain.ErrNotFound
}

type MockUserRepo struct {
	mu    sync.Mutex
	Users map[string]*domain.User
}

func NewMockUserRepo() *MockUserRepo {
	return &MockUserRepo{Users: make(map[string]*domain.User)}
}

func (m *MockUserRepo) Create(ctx context.Context, externalID string) (*domain.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.Users[externalID]; ok {
		return nil, domain.ErrUserAlreadyExists
	}
	u := &domain.User{ID: int64(len(m.Users) + 1), ExternalID: externalID}
	m.Users[externalID] = u
	return u, nil
}

func (m *MockUserRepo) GetByExternalID(ctx context.Context, externalID string) (*domain.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if u, ok := m.Users[externalID]; ok {
		cp := *u
		return &cp, nil
	}
	return nil, domain.ErrNotFound
}

func (m *MockUserRepo) GetByID(ctx context.Context, id int64) (*domain.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, u := range m.Users {
		if u.ID == id {
			return u, nil
		}
	}
	return nil, domain.ErrNotFound
}

type MockQARepo struct {
	mu  sync.Mutex
	QAs []*domain.QAHistory
}

func NewMockQARepo() *MockQARepo {
	return &MockQARepo{}
}

func (m *MockQARepo) Create(ctx context.Context, qa *domain.QAHistory) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	qa.ID = int64(len(m.QAs) + 1)
	m.QAs = append(m.QAs, qa)
	return qa.ID, nil
}

func (m *MockQARepo) DeleteByMeetingID(ctx context.Context, meetingID int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	var filtered []*domain.QAHistory
	for _, qa := range m.QAs {
		if qa.MeetingID != meetingID {
			filtered = append(filtered, qa)
		}
	}
	m.QAs = filtered
	return nil
}

type MockApiKeyRepo struct {
	Keys map[string]int64 // key_hash -> userID
}

func NewMockApiKeyRepo() *MockApiKeyRepo {
	return &MockApiKeyRepo{Keys: make(map[string]int64)}
}

func (m *MockApiKeyRepo) Create(ctx context.Context, userID int64, keyHash string) error {
	m.Keys[keyHash] = userID
	return nil
}

func (m *MockApiKeyRepo) GetUserIDByKey(ctx context.Context, keyHash string) (int64, error) {
	if id, ok := m.Keys[keyHash]; ok {
		return id, nil
	}
	return 0, domain.ErrNotFound
}

type MockSpeechClient struct {
	Text string
	Err  error
}

func (m *MockSpeechClient) Transcribe(ctx context.Context, path string) (string, error) {
	return m.Text, m.Err
}

type MockLLMClient struct {
	Summary string
	Answer_ string
	Err     error
}

func (m *MockLLMClient) Summarize(ctx context.Context, text string) (string, error) {
	return m.Summary, m.Err
}

func (m *MockLLMClient) Answer(ctx context.Context, q, ctx_ string) (string, error) {
	return m.Answer_, m.Err
}

type MockTaskStorage struct {
	mu        sync.Mutex
	Tasks     map[int64]*domain.ProcessingTask
	Meetings  map[int64]*domain.Meeting
	Transcs   map[int64]*domain.Transcription
	Summaries map[int64]*domain.Summary
}

func NewMockTaskStorage() *MockTaskStorage {
	return &MockTaskStorage{
		Tasks:     make(map[int64]*domain.ProcessingTask),
		Meetings:  make(map[int64]*domain.Meeting),
		Transcs:   make(map[int64]*domain.Transcription),
		Summaries: make(map[int64]*domain.Summary),
	}
}

func (m *MockTaskStorage) SetMeeting(mt *domain.Meeting) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Meetings[mt.ID] = mt
}

func (m *MockTaskStorage) ListPending(ctx context.Context) ([]domain.ProcessingTask, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var list []domain.ProcessingTask
	for _, t := range m.Tasks {
		if t.Status == string(domain.StatusCreated) || t.Status == string(domain.StatusProcessing) || t.Status == string(domain.StatusTranscribed) || t.Status == string(domain.StatusSummarized) {
			list = append(list, *t)
		}
	}
	return list, nil
}

func (m *MockTaskStorage) UpdateStatus(ctx context.Context, meetingID int64, status string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if t, ok := m.Tasks[meetingID]; ok {
		t.Status = status
		return nil
	}
	return domain.ErrNotFound
}

func (m *MockTaskStorage) SaveTranscription(ctx context.Context, meetingID int64, text string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Transcs[meetingID] = &domain.Transcription{MeetingID: meetingID, Text: text}
	return nil
}

func (m *MockTaskStorage) SaveSummary(ctx context.Context, meetingID int64, text string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Summaries[meetingID] = &domain.Summary{MeetingID: meetingID, Text: text}
	return nil
}

func (m *MockTaskStorage) MarkFailed(ctx context.Context, meetingID int64, errMsg string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if t, ok := m.Tasks[meetingID]; ok {
		t.Status = string(domain.StatusFailed)
	}
	if mt, ok := m.Meetings[meetingID]; ok {
		mt.Status = string(domain.StatusFailed)
		mt.ErrorMessage = errMsg
	}
	return nil
}

func (m *MockTaskStorage) MarkCompleted(ctx context.Context, meetingID int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if t, ok := m.Tasks[meetingID]; ok {
		t.Status = string(domain.StatusCompleted)
	}
	if mt, ok := m.Meetings[meetingID]; ok {
		mt.Status = string(domain.StatusCompleted)
	}
	return nil
}

func (m *MockTaskStorage) GetTranscription(ctx context.Context, meetingID int64) (*domain.Transcription, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if t, ok := m.Transcs[meetingID]; ok {
		return t, nil
	}
	return nil, domain.ErrNotFound
}

func (m *MockTaskStorage) GetMeetingByID(ctx context.Context, meetingID int64) (*domain.Meeting, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if mt, ok := m.Meetings[meetingID]; ok {
		return mt, nil
	}
	return nil, domain.ErrNotFound
}

func (m *MockTaskStorage) UpdateMeetingStatus(ctx context.Context, meetingID int64, status string, errMsg *string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if mt, ok := m.Meetings[meetingID]; ok {
		mt.Status = status
		if errMsg != nil {
			mt.ErrorMessage = *errMsg
		}
		return nil
	}
	return domain.ErrNotFound
}
