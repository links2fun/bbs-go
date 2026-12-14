package services

import (
	"testing"

	"bbs-go/internal/models"
	"bbs-go/internal/models/constants"
	"bbs-go/internal/pkg/config"
)

// TestTopicLikeRejectsSelf 验证：用户不能给自己发布的话题点赞，别人可以正常点赞。
func TestTopicLikeRejectsSelf(t *testing.T) {
	// locales.Get 依赖全局配置，这里给定默认语言，避免测试环境空指针
	config.Instance = &config.Config{Language: config.DefaultLanguage}

	db := setupTestDB(t)
	if err := db.AutoMigrate(&models.Topic{}, &models.UserLike{}); err != nil {
		t.Fatalf("auto migrate: %v", err)
	}

	const (
		authorId int64 = 1001
		otherId  int64 = 1002
	)

	topic := &models.Topic{
		UserId:     authorId,
		CategoryId: 1,
		Title:      "self like test",
		Content:    "content",
		Status:     constants.StatusOk,
	}
	if err := db.Create(topic).Error; err != nil {
		t.Fatalf("create topic: %v", err)
	}

	// 1. 作者给自己点赞，必须被拒绝
	if err := UserLikeService.TopicLike(authorId, topic.Id); err == nil {
		t.Fatal("expect error when author likes own topic, got nil")
	} else {
		t.Logf("self like rejected: %s", err.Error())
	}

	// 拒绝后不应该留下点赞记录，点赞数也不应变化
	if UserLikeService.Exists(authorId, constants.EntityTopic, topic.Id) {
		t.Fatal("self like should not create user_like record")
	}
	var afterReject models.Topic
	if err := db.First(&afterReject, topic.Id).Error; err != nil {
		t.Fatalf("reload topic: %v", err)
	}
	if afterReject.LikeCount != 0 {
		t.Fatalf("expect like_count 0 after self like rejection, got %d", afterReject.LikeCount)
	}

	// 2. 其他用户点赞应当成功
	if err := UserLikeService.TopicLike(otherId, topic.Id); err != nil {
		t.Fatalf("other user like topic: %v", err)
	}
	if !UserLikeService.Exists(otherId, constants.EntityTopic, topic.Id) {
		t.Fatal("expect user_like record for other user")
	}
	var afterLike models.Topic
	if err := db.First(&afterLike, topic.Id).Error; err != nil {
		t.Fatalf("reload topic: %v", err)
	}
	if afterLike.LikeCount != 1 {
		t.Fatalf("expect like_count 1 after other user like, got %d", afterLike.LikeCount)
	}
}