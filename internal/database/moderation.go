package database

import (
	"context"
	"time"

	m "github.com/cufee/aftermath/internal/database/gen/public/model"
	t "github.com/cufee/aftermath/internal/database/gen/public/table"
	"github.com/cufee/aftermath/internal/database/models"
	s "github.com/go-jet/jet/v2/postgres"
)

func (c *client) CreateModerationRequest(ctx context.Context, request models.ModerationRequest) (models.ModerationRequest, error) {
	model := request.Model()
	stmt := t.ModerationRequest.
		INSERT(t.ModerationRequest.AllColumns).
		MODEL(model).
		RETURNING(t.ModerationRequest.AllColumns)

	err := c.query(ctx, stmt, &model)
	if err != nil {
		return models.ModerationRequest{}, err
	}

	return models.ToModerationRequest(&model), nil
}

func (c *client) GetModerationRequest(ctx context.Context, id string) (models.ModerationRequest, error) {
	stmt := t.ModerationRequest.
		SELECT(t.ModerationRequest.AllColumns).
		WHERE(t.ModerationRequest.ID.EQ(s.String(id)))

	var result m.ModerationRequest
	err := c.query(ctx, stmt, &result)
	if err != nil {
		return models.ModerationRequest{}, err
	}

	return models.ToModerationRequest(&result), nil
}

func (c *client) FindUserModerationRequests(ctx context.Context, userID string, referenceIDs []string, status []models.ModerationStatus, since time.Time) ([]models.ModerationRequest, error) {
	where := []s.BoolExpression{
		t.ModerationRequest.RequestorID.EQ(s.String(userID)),
		t.ModerationRequest.UpdatedAt.GT(timeToField(since)),
	}

	if referenceIDs != nil {
		where = append(where, t.ModerationRequest.ReferenceID.IN(stringsToExp(referenceIDs)...))
	}
	if status != nil {
		var s []string
		for _, st := range status {
			s = append(s, string(st))
		}
		where = append(where, t.ModerationRequest.ActionStatus.IN(stringsToExp(s)...))
	}

	var records []m.ModerationRequest
	stmt := t.ModerationRequest.
		SELECT(t.ModerationRequest.AllColumns).
		WHERE(s.AND(where...)).
		ORDER_BY(t.ModerationRequest.CreatedAt.DESC())

	err := c.query(ctx, stmt, &records)
	if err != nil {
		return nil, err
	}

	var requests []models.ModerationRequest
	for _, r := range records {
		requests = append(requests, models.ToModerationRequest(&r))
	}
	return requests, nil
}

func (c *client) UpdateModerationRequest(ctx context.Context, request models.ModerationRequest) (models.ModerationRequest, error) {
	model := request.Model()
	stmt := t.ModerationRequest.
		UPDATE(t.ModerationRequest.AllColumns.Except(
			t.ModerationRequest.ID,
			t.ModerationRequest.CreatedAt,
			t.ModerationRequest.RequestorID,
			t.ModerationRequest.ReferenceID,
		)).
		MODEL(model).
		WHERE(t.ModerationRequest.ID.EQ(s.String(request.ID))).
		RETURNING(t.ModerationRequest.AllColumns)

	err := c.query(ctx, stmt, &model)
	if err != nil {
		return models.ModerationRequest{}, err
	}

	return models.ToModerationRequest(&model), nil
}

// ResolveModerationRequest saves the decision about a submitted request, it returns ErrNotFound if the request was already reviewed
//   - publish replaces the current user content of the same type, the submission has to exist
//   - the submission is always deleted
func (c *client) ResolveModerationRequest(ctx context.Context, request models.ModerationRequest, submissionID string, publish *models.UserContent, restriction *models.UserRestriction) error {
	return c.withTx(ctx, func(tx *transaction) error {
		stmt := t.ModerationRequest.
			UPDATE(t.ModerationRequest.AllColumns.Except(
				t.ModerationRequest.ID,
				t.ModerationRequest.CreatedAt,
				t.ModerationRequest.RequestorID,
				t.ModerationRequest.ReferenceID,
			)).
			MODEL(request.Model()).
			WHERE(s.AND(
				t.ModerationRequest.ID.EQ(s.String(request.ID)),
				t.ModerationRequest.ActionStatus.EQ(s.String(string(models.ModerationStatusSubmitted))),
			)).
			RETURNING(t.ModerationRequest.ID)
		var updated m.ModerationRequest
		if err := tx.query(ctx, stmt, &updated); err != nil {
			return err
		}

		var submission m.UserContent
		err := tx.query(ctx, t.UserContent.DELETE().WHERE(s.AND(
			t.UserContent.ID.EQ(s.String(submissionID)),
			t.UserContent.UserID.EQ(s.String(request.RequestorID)),
			t.UserContent.Type.EQ(s.String(string(models.UserContentTypeInModeration))),
		)).RETURNING(t.UserContent.ID), &submission)
		if err != nil && (publish != nil || !IsNotFound(err)) {
			return err
		}
		if publish != nil {
			if _, err := tx.exec(ctx, replaceUserContent(*publish)); err != nil {
				return err
			}
			if publish.Type == models.UserContentTypePersonalBackground {
				if _, err := tx.exec(ctx, setUserTheme(publish.UserID, models.BackgroundThemeID)); err != nil {
					return err
				}
			}
		}
		if restriction != nil {
			if _, err := tx.exec(ctx, t.UserRestriction.INSERT(t.UserRestriction.AllColumns).MODEL(restriction.Model())); err != nil {
				return err
			}
		}
		return nil
	})
}

func (c *client) GetUserRestriction(ctx context.Context, id string) (models.UserRestriction, error) {
	var record m.UserRestriction
	err := c.query(ctx, t.UserRestriction.SELECT(t.UserRestriction.AllColumns).WHERE(t.UserRestriction.ID.EQ(s.String(id))), &record)
	if err != nil {
		return models.UserRestriction{}, err
	}

	return models.ToUserRestriction(&record), nil
}

func (c *client) GetUserRestrictions(ctx context.Context, userID string) ([]models.UserRestriction, error) {
	var record []m.UserRestriction
	err := c.query(ctx, t.UserRestriction.SELECT(t.UserRestriction.AllColumns).WHERE(t.UserRestriction.UserID.EQ(s.String(userID))), &record)
	if err != nil {
		return nil, err
	}

	var restrictions []models.UserRestriction
	for _, r := range record {
		restrictions = append(restrictions, models.ToUserRestriction(&r))
	}

	return restrictions, nil
}

func (c *client) CreateUserRestriction(ctx context.Context, data models.UserRestriction) (models.UserRestriction, error) {
	model := data.Model()
	stmt := t.UserRestriction.INSERT(t.UserRestriction.AllColumns).MODEL(model).RETURNING(t.UserRestriction.AllColumns)
	err := c.query(ctx, stmt, &model)
	if err != nil {
		return models.UserRestriction{}, err
	}
	return models.ToUserRestriction(&model), nil
}

func (c *client) UpdateUserRestriction(ctx context.Context, data models.UserRestriction) (models.UserRestriction, error) {
	model := data.Model()
	stmt := t.UserRestriction.
		UPDATE(
			t.UserRestriction.UpdatedAt,
			t.UserRestriction.PublicReason,
			t.UserRestriction.ModeratorComment,
			t.UserRestriction.ExpiresAt,
			t.UserRestriction.Events,
		).
		WHERE(t.UserRestriction.ID.EQ(s.String(data.ID))).
		MODEL(model).
		RETURNING(t.UserRestriction.AllColumns)
	err := c.query(ctx, stmt, &model)
	if err != nil {
		return models.UserRestriction{}, err
	}
	return models.ToUserRestriction(&model), nil
}
