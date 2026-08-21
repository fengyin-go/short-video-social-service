package store

import "shortvideo/internal/model"

func (s *MemoryStore) CreateLike(l *model.Like) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.likes {
		if exist.VideoID == l.VideoID && exist.UserID == l.UserID {
			return ErrConflict
		}
	}
	s.likes[l.ID] = l
	return nil
}

func (s *MemoryStore) GetLike(id string) (*model.Like, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	l, ok := s.likes[id]
	if !ok {
		return nil, ErrNotFound
	}
	return l, nil
}

func (s *MemoryStore) ListLikes() []*model.Like {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Like, 0, len(s.likes))
	for _, l := range s.likes {
		list = append(list, l)
	}
	return list
}

func (s *MemoryStore) DeleteLike(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.likes[id]; !ok {
		return ErrNotFound
	}
	delete(s.likes, id)
	return nil
}

func (s *MemoryStore) GetLikeByVideoAndUser(videoID, userID string) (*model.Like, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, l := range s.likes {
		if l.VideoID == videoID && l.UserID == userID {
			return l, nil
		}
	}
	return nil, ErrNotFound
}
