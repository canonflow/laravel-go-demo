package dto

import (
	"app/models"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type NewPost struct {
	Title  string `json:"title"`
	Body   string `json:"body"`
	UserID int64  `json:"user_id"`
}

type UpdatePost struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func (f *NewPost) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255), model.Unique[models.Post]()),
		rule.Field(&f.Body, rule.Required),
		rule.Field(&f.UserID, rule.Required, model.Exists[models.User]("id")),
	)
}

func (f *UpdatePost) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required),
		rule.Field(&f.Body, rule.Required),
	)
}
