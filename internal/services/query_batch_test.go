package services

import (
	"testing"

	"bbs-go/internal/models"
	"bbs-go/internal/models/constants"
)

// TestCategoryGetInIds 批量取分类：一次查询返回映射，缺失 id 不出现在结果里。
func TestCategoryGetInIds(t *testing.T) {
	db := setupTestDB(t)
	if err := db.AutoMigrate(&models.Category{}); err != nil {
		t.Fatalf("auto migrate: %v", err)
	}

	db.Create(&models.Category{Model: models.Model{Id: 11}, Name: "c11", Status: constants.StatusOk})
	db.Create(&models.Category{Model: models.Model{Id: 12}, Name: "c12", Status: constants.StatusOk})

	got := CategoryService.GetInIds([]int64{11, 12, 99})
	if len(got) != 2 {
		t.Fatalf("expect 2 categories, got %d", len(got))
	}
	if got[11] == nil || got[11].Name != "c11" {
		t.Fatalf("category 11 mismatch: %+v", got[11])
	}
	if got[99] != nil {
		t.Fatalf("category 99 should be absent")
	}
	if CategoryService.GetInIds(nil) != nil {
		t.Fatalf("empty ids should return nil")
	}
}

// TestTopicTagsBatch 批量取话题标签：按话题分组，且能一次覆盖多个话题。
func TestTopicTagsBatch(t *testing.T) {
	db := setupTestDB(t)
	if err := db.AutoMigrate(&models.TopicTag{}, &models.Tag{}); err != nil {
		t.Fatalf("auto migrate: %v", err)
	}

	db.Create(&models.Tag{Model: models.Model{Id: 201}, Name: "t201", Status: constants.StatusOk})
	db.Create(&models.Tag{Model: models.Model{Id: 202}, Name: "t202", Status: constants.StatusOk})
	db.Create(&models.TopicTag{Model: models.Model{Id: 1}, TopicId: 301, TagId: 201, Status: constants.StatusOk})
	db.Create(&models.TopicTag{Model: models.Model{Id: 2}, TopicId: 301, TagId: 202, Status: constants.StatusOk})
	db.Create(&models.TopicTag{Model: models.Model{Id: 3}, TopicId: 302, TagId: 202, Status: constants.StatusOk})

	got := TopicService.GetTopicTagsBatch([]int64{301, 302, 303})
	if len(got[301]) != 2 {
		t.Fatalf("topic 301 should have 2 tags, got %d", len(got[301]))
	}
	if len(got[302]) != 1 {
		t.Fatalf("topic 302 should have 1 tag, got %d", len(got[302]))
	}
	if tags, ok := got[303]; !ok || len(tags) != 0 {
		t.Fatalf("topic 303 should map to empty tags, got %v (present=%v)", tags, ok)
	}
}

// TestGetRepliesBatch 批量取二级回复：每个父评论最多取 limit 条，按 id 升序，不串父级。
func TestGetRepliesBatch(t *testing.T) {
	db := setupTestDB(t)
	if err := db.AutoMigrate(&models.Comment{}); err != nil {
		t.Fatalf("auto migrate: %v", err)
	}

	const parentA, parentB int64 = 501, 502
	// A 下 5 条回复，B 下 2 条
	for i := 0; i < 5; i++ {
		db.Create(&models.Comment{
			Model: models.Model{Id: int64(600 + i)}, UserId: 1,
			EntityType: constants.EntityComment, EntityId: parentA,
			Content: "reply A", ContentType: constants.ContentTypeMarkdown, Status: constants.StatusOk,
		})
	}
	for i := 0; i < 2; i++ {
		db.Create(&models.Comment{
			Model: models.Model{Id: int64(700 + i)}, UserId: 1,
			EntityType: constants.EntityComment, EntityId: parentB,
			Content: "reply B", ContentType: constants.ContentTypeMarkdown, Status: constants.StatusOk,
		})
	}
	// 已删除的回复不应出现
	db.Create(&models.Comment{
		Model: models.Model{Id: 799}, UserId: 1,
		EntityType: constants.EntityComment, EntityId: parentA,
		Content: "deleted", ContentType: constants.ContentTypeMarkdown, Status: constants.StatusDeleted,
	})

	got, err := CommentService.GetRepliesBatch([]int64{parentA, parentB}, 3)
	if err != nil {
		t.Fatalf("batch replies: %v", err)
	}
	if len(got[parentA]) != 3 {
		t.Fatalf("parentA should return 3 replies, got %d", len(got[parentA]))
	}
	if len(got[parentB]) != 2 {
		t.Fatalf("parentB should return 2 replies, got %d", len(got[parentB]))
	}
	for i, reply := range got[parentA] {
		if reply.EntityId != parentA {
			t.Fatalf("reply %d belongs to %d, expect %d", i, reply.EntityId, parentA)
		}
		if reply.Id == 799 {
			t.Fatalf("deleted reply should not be returned")
		}
		if i > 0 && got[parentA][i-1].Id >= reply.Id {
			t.Fatalf("replies should be ordered by id asc")
		}
	}
	if len(got[501]) != 3 || got[501][2].Id != 602 {
		t.Fatalf("parentA first 3 replies should be 600,601,602, got %+v", got[501])
	}
}