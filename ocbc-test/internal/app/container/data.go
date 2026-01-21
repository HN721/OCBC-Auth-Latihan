package container

import (
	auth "ocbc/internal/module/auth/handler"
	usecase "ocbc/internal/module/auth/usecase"
	data "ocbc/internal/module/encrypt/handler"

	dataAuth "ocbc/internal/module/auth/repository"
	dataRepo "ocbc/internal/module/encrypt/repository"
)

type DataContainer struct {
	DataHandler *data.DataHandler
	UserHandler *auth.AuthHandler
}

func NewDataContainer() *DataContainer {
	repo := dataRepo.NewDataRepository("OCBC")
	handler := data.NewDataHandler(repo)
	authRepo := dataAuth.NewUserRepository("AUTH")
	authUseCase := usecase.NewAuthUsecase(authRepo)
	authHandler := auth.NewAuthHandler(authUseCase)
	return &DataContainer{
		DataHandler: handler,
		UserHandler: authHandler,
	}
}
