package render

import (
	"bbs-go/internal/models"
	"bbs-go/internal/models/constants"
	"bbs-go/internal/models/resp"
	"bbs-go/internal/pkg/markdown"
	"bbs-go/internal/services"
	"html"
	"log/slog"
	"strconv"

	"github.com/mlogclub/simple/common/arrays"
	"github.com/mlogclub/simple/web"
)

// repliesLimit 一级评论默认内联展示的二级回复条数
const repliesLimit int64 = 3

func BuildComment(comment *models.Comment) *resp.CommentResponse {
	return doBuildComment(comment, nil, true, true, nil)
}

func BuildComments(comments []models.Comment, currentUser *models.User, isBuildReplies, isBuildQuote bool) []resp.CommentResponse {
	if len(comments) == 0 {
		return nil
	}

	likedCommentIds := getLikedCommentIds(comments, currentUser)
	repliesMap := getRepliesMap(comments, isBuildReplies)

	var ret []resp.CommentResponse
	for _, comment := range comments {
		item := doBuildComment(&comment, currentUser, isBuildReplies, isBuildQuote, repliesMap)
		item.Liked = arrays.Contains(comment.Id, likedCommentIds)
		ret = append(ret, *item)
	}
	return ret
}

// getRepliesMap 批量预取一级评论的二级回复，避免逐条评论查询（N+1）。
// 数据库不支持窗口函数时返回 nil，调用方回退到逐条查询。
func getRepliesMap(comments []models.Comment, isBuildReplies bool) map[int64][]models.Comment {
	if !isBuildReplies {
		return nil
	}
	var parentIds []int64
	for _, comment := range comments {
		if comment.CommentCount > 0 {
			parentIds = append(parentIds, comment.Id)
		}
	}
	if len(parentIds) == 0 {
		return nil
	}
	repliesMap, err := services.CommentService.GetRepliesBatch(parentIds, int(repliesLimit))
	if err != nil {
		slog.Warn("batch load comment replies failed, fallback to per-comment query", slog.Any("err", err))
		return nil
	}
	return repliesMap
}

func getLikedCommentIds(comments []models.Comment, currentUser *models.User) (likedCommentIds []int64) {
	if currentUser == nil || len(comments) == 0 {
		return
	}
	var commentIds []int64
	for _, comment := range comments {
		commentIds = append(commentIds, comment.Id)
	}
	likedCommentIds = services.UserLikeService.IsLiked(currentUser.Id, constants.EntityComment, commentIds)
	return
}

// doBuildComment 渲染评论
// isBuildReplies 是否渲染评论的二级回复，一级评论时要设置为true，其他时候都为false
// isBuildQuote 是否渲染评论的引用，二级回复时要设置为true，其他时候都为false
func doBuildComment(comment *models.Comment, currentUser *models.User, isBuildReplies, isBuildQuote bool, repliesMap map[int64][]models.Comment) *resp.CommentResponse {
	if comment == nil {
		return nil
	}

	ret := &resp.CommentResponse{
		Id:           comment.Id,
		User:         BuildUserInfoDefaultIfNull(comment.UserId),
		EntityType:   comment.EntityType,
		EntityId:     comment.EntityId,
		QuoteId:      comment.QuoteId,
		LikeCount:    comment.LikeCount,
		CommentCount: comment.CommentCount,
		ContentType:  comment.ContentType,
		IpLocation:   comment.IpLocation,
		Status:       comment.Status,
		CreateTime:   comment.CreateTime,
	}

	if comment.Status == constants.StatusOk {
		if comment.ContentType == constants.ContentTypeMarkdown {
			content := markdown.ToHTMLCached(comment.Content)
			ret.Content = handleHtmlContent(content)
		} else if comment.ContentType == constants.ContentTypeHtml {
			ret.Content = handleHtmlContent(comment.Content)
		} else {
			ret.Content = html.EscapeString(comment.Content)
		}
		ret.ImageList = BuildImageList(comment.ImageList)
	} else {
		ret.Content = "内容已删除"
	}

	if isBuildReplies && comment.CommentCount > 0 {
		var replies []models.Comment
		var nextCursor int64
		if repliesMap != nil {
			replies = repliesMap[comment.Id]
			// 与逐条查询保持一致：游标取最后一条回复的 id
			if len(replies) > 0 {
				nextCursor = replies[len(replies)-1].Id
			}
		} else {
			replies, nextCursor, _ = services.CommentService.GetReplies(comment.Id, 0, int(repliesLimit))
		}
		replyResults := BuildComments(replies, currentUser, false, true)
		ret.Replies = &web.CursorResult{
			Results: replyResults,
			Cursor:  strconv.FormatInt(nextCursor, 10),
			HasMore: comment.CommentCount > repliesLimit,
		}
	}

	if isBuildQuote && comment.QuoteId > 0 {
		quote := doBuildComment(services.CommentService.Get(comment.QuoteId), currentUser, false, false, nil)
		if quote != nil {
			ret.Quote = quote
		}
	}

	return ret
}
