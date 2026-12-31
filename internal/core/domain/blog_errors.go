package domain

import "errors"

// ErrBlogPostNotFound is returned when a post does not exist or is not visible to the caller.
var ErrBlogPostNotFound = errors.New("post not found")
