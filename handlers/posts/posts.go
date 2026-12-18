package posts

import (
	"fmt"
	"time"

	"app/internal/dto"
	"app/models"
	"app/services"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

func Index(r *web.Request) *web.Response {
	posts, err := model.Query[models.Post]().
		Latest("created_at").
		SimplePaginate(r, r.Page(5))
	if err != nil {
		return web.Fail(err)
	}

	timezone := services.From(r).Config.Timezone
	wib, err := time.LoadLocation(timezone)
	if err != nil {
		wib = time.FixedZone("wib", 7*60*60)
	}

	posts = posts.Map(func(post models.Post) models.Post {
		p := &post

		p.CreatedAt = post.CreatedAt.In(wib)
		p.UpdatedAt = post.UpdatedAt.In(wib)

		if post.PublishedAt != nil {
			publishedAt := post.PublishedAt.In(wib)
			p.PublishedAt = &publishedAt
		}

		return post
	})

	return web.JSON(dto.APIResponse{
		Status: true,
		Data:   posts,
	})
}

func Show(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return web.Fail(err)
	}

	timezone := services.From(r).Config.Timezone
	wib, err := time.LoadLocation(timezone)
	if err != nil {
		wib = time.FixedZone("wib", 7*60*60)
	}

	post.CreatedAt = post.CreatedAt.In(wib)
	post.UpdatedAt = post.UpdatedAt.In(wib)
	if post.PublishedAt != nil {
		publishedAt := post.PublishedAt.In(wib)
		post.PublishedAt = &publishedAt
	}

	return web.JSON(dto.APIResponse{
		Status: true,
		Data:   post,
	})
}

func Create(r *web.Request) *web.Response {
	form, err := r.Validate[dto.NewPost]()
	if err != nil {
		return web.Fail(err)
	}

	data := models.Post{
		Title:  form.Title,
		Body:   form.Body,
		UserID: form.UserID,
	}
	if err := model.Create(r, &data); err != nil {
		return web.Fail(err)
	}

	timezone := services.From(r).Config.Timezone
	wib, err := time.LoadLocation(timezone)
	if err != nil {
		wib = time.FixedZone("wib", 7*60*60)
	}

	data.CreatedAt = data.CreatedAt.In(wib)
	data.UpdatedAt = data.UpdatedAt.In(wib)
	if data.PublishedAt != nil {
		publishedAt := data.PublishedAt.In(wib)
		data.PublishedAt = &publishedAt
	}

	return web.JSON(dto.APIResponse{
		Status: true,
		Data:   data,
	})
}

func Update(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[dto.UpdatePost]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &post, db.Values{
		"title": form.Title,
		"body":  form.Body,
	}); err != nil {
		return web.Fail(err)
	}

	timezone := services.From(r).Config.Timezone
	wib, err := time.LoadLocation(timezone)
	if err != nil {
		wib = time.FixedZone("wib", 7*60*60)
	}

	post.CreatedAt = post.CreatedAt.In(wib)
	post.UpdatedAt = post.UpdatedAt.In(wib)
	if post.PublishedAt != nil {
		publishedAt := post.PublishedAt.In(wib)
		post.PublishedAt = &publishedAt
	}

	return web.JSON(dto.APIResponse{
		Status: true,
		Data:   post,
	})
}

func Destroy(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return web.Fail(err)
	}

	postTitle := post.Title

	if err := model.Delete(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.JSON(dto.APIResponse{
		Status: true,
		Data:   fmt.Sprintf("'%s' deleted successfully", postTitle),
	})
}
