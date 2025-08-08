package yweet

type AttachmentRequest struct {
	ImageID     int    `json:"image_id"`
	Description string `json:"description"`
}

type PostYweetRequest struct {
	Yweet  string              `json:"yweet"`
	Images []AttachmentRequest `json:"images,omitempty"`
}