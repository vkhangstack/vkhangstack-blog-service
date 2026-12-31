package main

import (
	"embed"

	"github.com/vkhangstack/hexagonal-architecture/internal/core/domain"
)

// Content files hold HTML exactly as the backoffice Tiptap editor saves it.
//
//go:embed content/*.html
var contentFS embed.FS

// slugPrefix marks seeded posts, so -clean can never match a real one.
const slugPrefix = "seed-"

type seedPost struct {
	file     string // content/<file>.html; also the slug, after slugPrefix
	title    string
	excerpt  string
	cover    string
	category string
	tags     []string
	status   domain.PostStatus
	daysAgo  int // publish date, for published posts
}

type named struct{ slug, name string }

var seedCategories = []named{
	{"backend", "Backend"},
	{"frontend", "Frontend"},
	{"devops", "DevOps"},
}

var seedTags = []named{
	{"go", "Go"},
	{"postgresql", "PostgreSQL"},
	{"nextjs", "Next.js"},
	{"docker", "Docker"},
	{"tutorial", "Hướng dẫn"},
}

const unsplash = "https://images.unsplash.com/"

var seedPosts = []seedPost{
	{
		file: "dinh-dang-bai-viet", title: "Mọi định dạng trong trình soạn thảo",
		excerpt:  "Bài mẫu dùng tất cả định dạng của trình soạn thảo để kiểm tra giao diện blog.",
		cover:    unsplash + "photo-1550439062-609e1531270e?q=80&w=1600&auto=format&fit=crop",
		category: "frontend", tags: []string{"tutorial", "nextjs"}, status: domain.PostStatusPublished, daysAgo: 1,
	},
	{
		file: "hexagonal-architecture-go", title: "Kiến trúc lục giác trong Go",
		excerpt:  "Tách nghiệp vụ khỏi hạ tầng bằng port và adapter.",
		cover:    unsplash + "photo-1677442136019-21780ecad995?q=80&w=1600&auto=format&fit=crop",
		category: "backend", tags: []string{"go", "tutorial"}, status: domain.PostStatusPublished, daysAgo: 4,
	},
	{
		file: "cursor-pagination-postgresql", title: "Phân trang bằng con trỏ với PostgreSQL",
		excerpt:  "Vì sao OFFSET chậm dần và cách thay thế bằng con trỏ.",
		category: "backend", tags: []string{"postgresql", "go"}, status: domain.PostStatusPublished, daysAgo: 9,
	},
	{
		// No excerpt: the blog derives one from the content.
		file: "isr-nextjs", title: "Hiểu đúng về ISR trong Next.js",
		cover:    unsplash + "photo-1633356122544-f134324a6cee?q=80&w=1600&auto=format&fit=crop",
		category: "frontend", tags: []string{"nextjs"}, status: domain.PostStatusPublished, daysAgo: 15,
	},
	{
		file: "docker-multi-stage", title: "Docker multi-stage build cho ứng dụng Go",
		excerpt:  "Giảm kích thước image bằng cách tách bước biên dịch.",
		category: "devops", tags: []string{"docker", "go"}, status: domain.PostStatusPublished, daysAgo: 30,
	},
	{
		file: "ban-nhap", title: "Bản nháp mẫu", excerpt: "Chỉ hiển thị trong CMS.",
		category: "backend", tags: []string{"tutorial"}, status: domain.PostStatusDraft,
	},
	{
		file: "bai-luu-tru", title: "Bài lưu trữ mẫu", excerpt: "Chỉ hiển thị trong CMS.",
		category: "devops", status: domain.PostStatusArchived,
	},
}
