package service

import (
	"notes-api/internal/model"
	"notes-api/internal/repository"
)

type NoteService struct {
	repo *repository.NoteRepository
}

func NewNoteService(repo *repository.NoteRepository) *NoteService {
	return &NoteService{repo: repo}
}

func (s *NoteService) Create(note *model.Note) error {
	if note.Title == "" {
		return ErrInvalidData("title is required")
	}
	return s.repo.Create(note)
}

func (s *NoteService) GetAll() ([]model.Note, error) {
	return s.repo.GetAll()
}

func (s *NoteService) GetById(id int64) (*model.Note, error) {
	note, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if note == nil {
		return nil, ErrNotFound("note not found")
	}
	return note, nil
}

func (s *NoteService) Update(id int64, newNote *model.Note) (*model.Note, error) {
	existing, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, ErrNotFound("note not found")
	}

	existing.Title = newNote.Title
	existing.Content = newNote.Content

	if err := s.repo.Update(existing); err != nil {
		return nil, err
	}

	return existing, nil
}

func (s *NoteService) Delete(id int64) error {
	deleted, err := s.repo.Delete(id)
	if err != nil {
		return err
	}
	if !deleted {
		return ErrNotFound("note not found")
	}
	return nil
}

// simple data not found error
type ErrNotFound string

func (e ErrNotFound) Error() string {
	return string(e)
}

// simple validation error
type ErrInvalidData string

func (e ErrInvalidData) Error() string {
	return string(e)
}
