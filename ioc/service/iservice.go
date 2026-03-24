package service

import "dqq/go/frame/ioc/database/model"

type INewsRecommender interface {
	RecNews() []*model.News
}
