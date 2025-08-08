package yweet

import (
	"yatter-backend-go/app/domain/object/user"
	"yatter-backend-go/app/domain/object/yweet"
)

type UserResponse struct {
	ID             uint64 `json:"id"`
	Username       string `json:"username"`
	DisplayName    string `json:"display_name"`
	CreatedAt      string `json:"created_at"`
	FollowersCount int    `json:"followers_count"`
	FollowingCount int    `json:"following_count"`
	Note           string `json:"note"`
	Avatar         string `json:"avatar"`
	Header         string `json:"header"`
}

type ImageAttachment struct {
	ID          int    `json:"id"`
	Type        string `json:"type"`
	URL         string `json:"url"`
	Description string `json:"description"`
}

type PostYweetResponse struct {
	ID               uint64            `json:"id"`
	User             *UserResponse     `json:"user"`
	Content          string            `json:"content"`
	CreatedAt        string            `json:"created_at"`
	ImageAttachments []ImageAttachment `json:"image_attachments,omitempty"`
}

func toUserResponse(u *user.User) *UserResponse {
	return &UserResponse{
		ID:             u.ID(),
		Username:       u.Username(),
		DisplayName:    u.Username(), // TODO: 実際のdisplay_nameフィールドが必要
		CreatedAt:      u.CreatedAt().Format("2006-01-02T15:04:05.000Z"),
		FollowersCount: 0, // TODO: 実装が必要
		FollowingCount: 0, // TODO: 実装が必要
		Note:           "", // TODO: 実装が必要
		Avatar:         "", // TODO: 実装が必要
		Header:         "", // TODO: 実装が必要
	}
}

func toPostYweetResponse(yweet *yweet.Yweet, user *user.User, images []AttachmentRequest) *PostYweetResponse {
	imageAttachments := make([]ImageAttachment, len(images))
	for i, img := range images {
		imageAttachments[i] = ImageAttachment{
			ID:          img.ImageID,
			Type:        "image",
			URL:         "string", // TODO: 実装が必要
			Description: img.Description,
		}
	}

	return &PostYweetResponse{
		ID:               yweet.ID(),
		User:             toUserResponse(user),
		Content:          yweet.Content(),
		CreatedAt:        yweet.CreatedAt().Format("2006-01-02T15:04:05.000Z"),
		ImageAttachments: imageAttachments,
	}
}

// idでGetWeets+Userを取得
type GetYweetResponse struct {
	ID               uint64            `json:"id"`
	User             *UserResponse     `json:"user"`
	Content          string            `json:"content"`
	CreatedAt        string            `json:"created_at"`
	ImageAttachments []ImageAttachment `json:"image_attachments,omitempty"`
}

func toGetYweetResponse(yweet *yweet.Yweet, user *user.User) *GetYweetResponse {
	return &GetYweetResponse{
		ID:               yweet.ID(),
		User:             toUserResponse(user),
		Content:          yweet.Content(),
		CreatedAt:        yweet.CreatedAt().Format("2006-01-02T15:04:05.000Z"),
		ImageAttachments: []ImageAttachment{}, // TODO: 実装が必要
	}
}

