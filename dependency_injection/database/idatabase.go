package database

import "dqq/go/frame/dependency_injection/database/model"

type INewsDB interface {
	GetNews() []*model.News
}
