package main

import (
	"errors"
	"github.com/ntiGideon/internal/models"
	validator "github.com/ntiGideon/internal/validators"
	"net/http"
)

func (app *application) homepage(w http.ResponseWriter, r *http.Request) {
	pageData := app.newTemplate(r)

	app.render(w, r, http.StatusOK, "homepage.gohtml", pageData)
}

func (app *application) registerPage(w http.ResponseWriter, r *http.Request) {
	pageData := app.newTemplate(r)
	pageData.Form = models.RegisterDto{}

	app.render(w, r, http.StatusOK, "register.gohtml", pageData)
}

func (app *application) registerPost(w http.ResponseWriter, r *http.Request) {
	var form models.RegisterDto

	err := app.decodePostForm(r, &form)
	if err != nil {
		app.logger.Error("an error occurred while decoding")
		app.clientError(w, http.StatusBadRequest)
		return
	}

	err = r.ParseForm()
	if err != nil {
		app.logger.Error("could not parse form: ", "error", err.Error())
		app.clientError(w, http.StatusBadRequest)
		return
	}

	dto := models.RegisterDto{
		Username: r.PostForm.Get("username"),
		Password: r.PostForm.Get("password"),
		Email:    r.PostForm.Get("email"),
		Fullname: r.PostForm.Get("fullname"),
	}

	dto.CheckField(validator.NotBlank(dto.Username), "username", models.CannotBeBlankField)
	dto.CheckField(validator.NotBlank(dto.Password), "password", models.CannotBeBlankField)
	dto.CheckField(validator.NotBlank(dto.Email), "email", models.CannotBeBlankField)
	dto.CheckField(validator.Matches(dto.Email, validator.EmailRX), "email", models.ValidEmail)

	if !dto.Valid() {
		app.clientError(w, http.StatusBadRequest)
		data := app.newTemplateData(r)
		data.Form = dto
		app.render(w, r, http.StatusOK, models.RegisterURL, data)
		return
	}

	err = app.userClient.Register(r.Context(), &dto)
	if err != nil {
		if errors.Is(err, models.UsernameAlreadyExistsError) {
			dto.AddFieldError("username", "username already exists")
			data := app.newTemplateData(r)
			data.Form = dto
			app.render(w, r, http.StatusOK, models.RegisterURL, data)
		} else if errors.Is(err, models.EmailAlreadyExistsError) {
			dto.AddFieldError("email", "email already exists")
			data := app.newTemplateData(r)
			data.Form = dto
			app.render(w, r, http.StatusOK, models.RegisterURL, data)
		} else {
			app.serverError(w, r, err)
		}
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (app *application) loginPage(w http.ResponseWriter, r *http.Request) {
	pageData := app.newTemplate(r)

	app.render(w, r, http.StatusOK, "login.gohtml", pageData)
}
