package tests

import (
	"github.com/Nikita-Filonov/axiom"
)

type axiomUserData struct {
	Email string
}

type axiomUser struct {
	Email  string
	Active bool
}

type axiomUserClient struct{}

func (c *axiomUserClient) Create(data axiomUserData) *axiomUser {
	return &axiomUser{Email: data.Email, Active: true}
}

func (c *axiomUserClient) Deactivate(user *axiomUser) {
	user.Active = false
}

func (c *axiomUserClient) Delete(user *axiomUser) {
	*user = axiomUser{}
}

func userClientResource(_ *axiom.Runner) (any, func(), error) {

}
