package repo

import (
	"context"
	"errors"
	"fmt"
	"gorm-trial/internal/models"
	"time"
	"uuid"

	"gorm.io/gorm"
)

type NotesRepo struct {
	Db *gorm.DB
}

func GetRepo(db *gorm.DB) *NotesRepo {
	return &NotesRepo{Db: db}
}

func (nR *NotesRepo) Create(ctx context.Context, title string, description string, userid string) (*models.Note, error) {
	u_userid, err := uuid.Parse(userid)

	if err != nil {
		return nil, errors.New("Invalid userid")
	}

	var note models.Note = models.Note{
		UserID:      u_userid,
		Title:       title,
		Description: description,
	}

	result := gorm.WithResult()
	err = gorm.G[models.Note](nR.Db, result).Create(ctx, &note)

	if err != nil {
		return nil, fmt.Errorf("Something went wrong: %w", err)
	}

	return &note, nil

}

func (nR *NotesRepo) GetAll(
	ctx context.Context,
	userID string,
) ([]models.Note, error) {

	id, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid user_id: %w", err)
	}
	var notes []models.Note

	c_ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()
	result := nR.Db.
		WithContext(c_ctx).
		Where("user_id = ?", id).
		Order("updated_at DESC").
		Find(&notes)
	if result.Error != nil {

		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return []models.Note{}, nil
		}
		return nil, fmt.Errorf("Something went wrong: %w", result.Error)
	}
	return notes, nil
}

func (nR *NotesRepo) Update(ctx context.Context, title string, description string, noteId uuid.UUID, userid uuid.UUID) error {

	c_ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()

	rows, err := gorm.G[models.Note](nR.Db).Where("id = ? AND user_id = ?", noteId, userid).Updates(c_ctx, models.Note{Title: title, Description: description})

	if err != nil {
		return errors.New("Something went wrong!")
	}

	if rows == 0 {
		return errors.New("Note wasnt found")
	}

	return nil

}

func (nR *NotesRepo) Delete(ctx context.Context, userId uuid.UUID, noteId uuid.UUID) error {
	c_ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()

	rows, err := gorm.G[models.Note](nR.Db).Where("id = ? AND user_id = ?", noteId, userId).Delete(c_ctx)
	if err != nil {
		return fmt.Errorf("Something went wrong:%w", err)
	}

	if rows == 0 {
		return errors.New("Item wasnt found")
	}
	return nil

}
