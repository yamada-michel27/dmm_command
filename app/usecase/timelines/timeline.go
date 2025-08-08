package timeline

import "context"

// interfaceはクエリに書く

// 実装構造体
type FindTimelines interface {
	timelineQuery query.timeQuery
	// NOTE:transactorっている？
}

// コンストラクタコンストラクタ
func NewFindTimelinesUseCase(
	// query.Timeline
) *FindTimelines  {
	return &FindTimelines
}


// 誰が投稿した投稿内容かを配列で返す

// [
//   {
//     "id": 123,
//     "user": {
//       "id": 0,
//       "username": "john",
//       "display_name": "John Doe",
//       "created_at": "2025-08-08T08:45:55.857Z",
//       "followers_count": 52,
//       "following_count": 128,
//       "note": "string",
//       "avatar": "string",
//       "header": "string"
//     },
//     "content": "this is example text",
//     "created_at": "2025-08-08T08:45:55.857Z",
//     "image_attachments": [
//       {
//         "id": 123,
//         "type": "image",
//         "url": "string",
//         "description": "string"
//       }
//     ]
//   }
// ]
