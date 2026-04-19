package controllers

import (
	"project-management/models"
	"project-management/services"
	"project-management/utils"

	"github.com/gofiber/fiber/v3"
	"github.com/jinzhu/copier"
)

type UserController struct{
	service services.UserService
}

func NewUserController(s services.UserService)*UserController{
	return & UserController{service: s}
}

func (c *UserController)Register(ctx fiber.Ctx)error{
	var user = new(models.User)

	//Check parsing url
	if err := ctx.Bind().Body(user); err!=nil{
		return utils.BadRequest(ctx, "fail to parse data", err.Error())
	}

	//register the user data
	if err := c.service.Register(user); err!=nil{
		return utils.BadRequest(ctx, "fail to register the user", err.Error())
	}

	var userResp models.UserResponse
	if err := copier.Copy(&userResp, &user); err!=nil{
		return utils.InternalServerError(ctx, "internal server error", err.Error())
	}


	return utils.Success(ctx, "register success", userResp)
}

func (c *UserController)Login(ctx fiber.Ctx)error{
	var body models.LoginBody
	if err := ctx.Bind().Body(&body); err!=nil{
		return utils.BadRequest(ctx, "Bad Request", err.Error())
	}
	user, err := c.service.Login(body.Email, body.Password)
	if err!=nil{
		return utils.Unauthorized(ctx, "unauthorized", err.Error())
	}

	token, err := utils.GenerateToken(user.ID, user.Role, user.Email, user.PublicId)
	if err!= nil{
		return utils.InternalServerError(ctx, "fail to generate token", err.Error())
	}

	
	refreshToken, err := utils.GenerateRefreshToken(user.ID)
	if err!= nil{
		return utils.InternalServerError(ctx, "fail to generate refresh token", err.Error())
	}

	var userResp models.UserResponse
	if err := copier.Copy(&userResp, &user);err!=nil{
		return utils.InternalServerError(ctx, "internal server error", err.Error())
	}

	return utils.Success(ctx, "login successful", fiber.Map{
		"access_token": token,
		"refresh_token": refreshToken,
		"user": userResp,
	})
}