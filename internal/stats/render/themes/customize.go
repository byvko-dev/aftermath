package themes

import (
	"context"
	"errors"
	"maps"

	"github.com/cufee/aftermath/internal/database"
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/stats/render"
)

// Customizable themes have settings. Every user has their own values, stored as user content.
type Customizable interface {
	Settings() []Setting
	// Customize returns the same theme drawn with these values.
	// It returns ErrIncomplete when one is missing that the theme cannot be drawn without.
	Customize(Values) (Theme, error)
}

var ErrIncomplete = errors.New("theme cannot be drawn without a setting the user does not have")

// Values are what a user picked, by the key of the setting.
type Values map[models.UserContentType][]byte

// Setting is a ChoiceSetting or an ImageSetting.
type Setting interface {
	// Key is the type of user content the value is stored as.
	Key() models.UserContentType
}

type ChoiceSetting interface {
	Setting
	Choices(context.Context) ([]Choice, error)
}

type Choice struct {
	Value string
	Name  string
}

// ImageSetting takes an upload. A moderator reviews it before it becomes the value.
type ImageSetting interface {
	Setting
	// Prepare turns an uploaded JPEG or PNG file into the value.
	Prepare(file []byte) ([]byte, error)
}

// Settings are what users can change about a theme, nothing for most.
func (t Theme) Settings() []Setting {
	if t.Custom == nil {
		return nil
	}
	return t.Custom.Settings()
}

// FindSetting also returns the theme it belongs to.
func FindSetting(key models.UserContentType) (Theme, Setting, bool) {
	for _, theme := range All {
		for _, setting := range theme.Settings() {
			if setting.Key() == key {
				return theme, setting, true
			}
		}
	}
	return Theme{}, nil, false
}

func SaveValue(ctx context.Context, db database.Client, userID string, setting Setting, value []byte) error {
	_, err := db.ReplaceUserContent(ctx, models.UserContent{Type: setting.Key(), UserID: userID, ReferenceID: userID, Value: value})
	return err
}

func (t Theme) values(ctx context.Context, db database.Client, userID string) (Values, error) {
	values := make(Values)
	for _, setting := range t.Settings() {
		content, err := db.GetUserContentByType(ctx, userID, setting.Key())
		if database.IsNotFound(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		values[setting.Key()] = content.Value
	}
	return values, nil
}

func (t Theme) customized(ctx context.Context, db database.Client, userID string) (Theme, error) {
	if t.Custom == nil {
		return t, nil
	}
	values, err := t.values(ctx, db, userID)
	if err != nil {
		return Theme{}, err
	}
	return t.Custom.Customize(values)
}

// Preview draws a card with values the user has not saved yet, next to the ones they have.
func (t Theme) Preview(ctx context.Context, db database.Client, userID string, unsaved Values, card render.Session) (render.Image, error) {
	if t.Custom != nil {
		values, err := t.values(ctx, db, userID)
		if err != nil {
			return render.Image{}, err
		}
		maps.Copy(values, unsaved)
		if t, err = t.Custom.Customize(values); err != nil {
			return render.Image{}, err
		}
	}
	return t.Session(ctx, card)
}
