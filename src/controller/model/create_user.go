package model

import (
	"fmt"

	"github.com/ehn7/golab.git/src/configuration/logger"
	"github.com/ehn7/golab.git/src/configuration/rest_err"
	"go.uber.org/zap"
)

func (ud *UserDomain) CreateUser() *rest_err.RestErr {

	logger.Info("Init createUser model", zap.String("journey", "createUser"))

	ud.EncryptPassword()

	fmt.Println(ud)

	return nil
}
