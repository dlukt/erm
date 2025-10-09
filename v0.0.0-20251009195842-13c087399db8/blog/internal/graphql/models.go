package graphql

// User implements the Node interface for GraphQL
type User struct {
	ID          string  `json:"id"`
	Sub         string  `json:"sub"`
	Email       string  `json:"email"`
	Username    string  `json:"username"`
	DisplayName string  `json:"displayName"`
	Avatar      *string `json:"avatar,omitempty"`
	Bio         *string `json:"bio,omitempty"`
	CreatedAt   string  `json:"createdAt"`
	UpdatedAt   string  `json:"updatedAt"`
}

// IsNode implements the Node interface
func (User) IsNode() {}

// GetID implements the Node interface
func (this User) GetID() string {
	return this.ID
}

// Blog implements the Node interface for GraphQL
type Blog struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	Slug        string  `json:"slug"`
	OwnerID     string  `json:"ownerId"`
	CreatedAt   string  `json:"createdAt"`
	UpdatedAt   string  `json:"updatedAt"`
}

// IsNode implements the Node interface
func (Blog) IsNode() {}

// GetID implements the Node interface
func (this Blog) GetID() string {
	return this.ID
}

// Post implements the Node interface for GraphQL
type Post struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Slug        string  `json:"slug"`
	Content     string  `json:"content"`
	Published   bool    `json:"published"`
	AuthorID    string  `json:"authorId"`
	BlogID      string  `json:"blogId"`
	CreatedAt   string  `json:"createdAt"`
	UpdatedAt   string  `json:"updatedAt"`
	PublishedAt *string `json:"publishedAt,omitempty"`
	DeletedAt   *string `json:"deletedAt,omitempty"`
}

// IsNode implements the Node interface
func (Post) IsNode() {}

// GetID implements the Node interface
func (this Post) GetID() string {
	return this.ID
}

// Comment implements the Node interface for GraphQL
type Comment struct {
	ID              string  `json:"id"`
	Content         string  `json:"content"`
	AuthorID        string  `json:"authorId"`
	PostID          string  `json:"postId"`
	ParentCommentID *string `json:"parentCommentId,omitempty"`
	CreatedAt       string  `json:"createdAt"`
	UpdatedAt       string  `json:"updatedAt"`
	DeletedAt       *string `json:"deletedAt,omitempty"`
}

// IsNode implements the Node interface
func (Comment) IsNode() {}

// GetID implements the Node interface
func (this Comment) GetID() string {
	return this.ID
}

// Tag implements the Node interface for GraphQL
type Tag struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Slug        string  `json:"slug"`
	Description *string `json:"description,omitempty"`
	Color       *string `json:"color,omitempty"`
	CreatedAt   string  `json:"createdAt"`
	UpdatedAt   string  `json:"updatedAt"`
}

// IsNode implements the Node interface
func (Tag) IsNode() {}

// GetID implements the Node interface
func (this Tag) GetID() string {
	return this.ID
}

// BlogRole implements the Node interface for GraphQL
type BlogRole struct {
	ID        string `json:"id"`
	UserID    string `json:"userId"`
	BlogID    string `json:"blogId"`
	Role      string `json:"role"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

// IsNode implements the Node interface
func (BlogRole) IsNode() {}

// GetID implements the Node interface
func (this BlogRole) GetID() string {
	return this.ID
}
