package repo

import "template-admin/svc"

type Repo struct {
	svc *svc.Context
}

func NewRepo(svc *svc.Context) *Repo {
	return &Repo{
		svc: svc,
	}
}
