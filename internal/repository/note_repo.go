package repository

import (
	"database/sql"
	"notes-api/internal/model"
)

type NoteRepository struct {
	DB *sql.DB
}

func NewNoteRepository(db *sql.DB) *NoteRepository {
	return &NoteRepository{DB: db}
}

func (r *NoteRepository) Create(note *model.Note) error {
	query := `
		INSERT INTO notes (title, content)
		VALUES ($1, $2)
		RETURNING id, created_at
	`

	return r.DB.QueryRow(query, note.Title, note.Content).Scan(&note.ID, &note.CreatedAt)
}

func (r *NoteRepository) GetAll() ([]model.Note, error) {
	rows, err := r.DB.Query(`SELECT id, title, content, created_at FROM notes ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notes []model.Note
	for rows.Next() {
		var n model.Note
		if err := rows.Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt); err != nil {
			return nil, err
		}
		notes = append(notes, n)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return notes, nil
}

func (r *NoteRepository) GetByID(id int64) (*model.Note, error) {
	query := `SELECT id, title, content, created_at FROM notes WHERE id = $1`
	row := r.DB.QueryRow(query, id)

	var n model.Note

	if err := row.Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, err
		}
		return nil, err
	}
	return &n, nil
}

func (r *NoteRepository) Update(note *model.Note) error {
	query := `
		UPDATE notes
		SET title = $1, content = $2
		WHERE id = $3
		RETURNING created_at
`
	err := r.DB.QueryRow(query, note.Title, note.Content, note.ID).Scan(&note.CreatedAt)
	if err == sql.ErrNoRows {
		return nil
	}
	return err
}

func (r *NoteRepository) Delete(id int64) (bool, error) {
	query := `DELETE FROM notes WHERE id = $1`
	result, err := r.DB.Exec(query, id)
	if err != nil {
		return false, err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return false, err
	}

	return rows > 0, nil
}
