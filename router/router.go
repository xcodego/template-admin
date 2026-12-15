package router

import (
	adminHandler "template-admin/handler/admin"
	appHandler "template-admin/handler/app"
	"template-admin/repo"
	"template-admin/svc"
)

type Router struct {
	svc          *svc.Context
	repo         *repo.Repo
	adminHandler *adminHandler.AdminHandler
	appHandler   *appHandler.AppHandler
}

func NewRouter(svc *svc.Context) *Router {
	repo := repo.NewRepo(svc)
	return &Router{
		svc:          svc,
		repo:         repo,
		adminHandler: adminHandler.NewAdminHandler(svc, repo),
		appHandler:   appHandler.NewAppHandler(svc, repo),
	}
}

func (r *Router) Start() {
	r.adminHandler.Start()
	r.appHandler.Start()

}

func (r *Router) Stop() {
}
