package models

import "time"

// Permission names. Check them with policies.Can or the rbac middleware.
const (
	PermAdminAccess      = "admin.access"
	PermPostsView        = "posts.view"
	PermPostsCreate      = "posts.create"
	PermPostsEdit        = "posts.edit"
	PermPostsEditAny     = "posts.edit_any"
	PermPostsDelete      = "posts.delete"
	PermPostsDeleteAny   = "posts.delete_any"
	PermPostsPublish     = "posts.publish"
	PermCategoriesManage = "categories.manage"
	PermTagsManage       = "tags.manage"
	PermPagesManage      = "pages.manage"
	PermMediaView        = "media.view"
	PermMediaUpload      = "media.upload"
	PermMediaDelete      = "media.delete"
	PermUsersView        = "users.view"
	PermUsersCreate      = "users.create"
	PermUsersEdit        = "users.edit"
	PermUsersDelete      = "users.delete"
	PermRolesManage      = "roles.manage"
	PermSettingsManage   = "settings.manage"
	PermActivityView     = "activity.view"
)

// Permission is one thing a role may allow.
type Permission struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Label     string    `json:"label"`
	GroupName string    `json:"group"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Roles      []Role `json:"-" model:"belongs_to_many"`
	RolesCount *int   `json:"roles_count,omitzero" model:"count"`
}

// PermissionDef describes a permission the seeder creates.
type PermissionDef struct {
	Name  string
	Label string
	Group string
}

// PermissionCatalogue is the single source of truth for permissions. Add a
// line here, run the seeder, and the role form shows the new permission.
var PermissionCatalogue = []PermissionDef{
	{PermAdminAccess, "Masuk ke area admin", "Umum"},

	{PermPostsView, "Melihat semua tulisan", "Tulisan"},
	{PermPostsCreate, "Membuat tulisan", "Tulisan"},
	{PermPostsEdit, "Mengedit tulisan sendiri", "Tulisan"},
	{PermPostsEditAny, "Mengedit tulisan siapa pun", "Tulisan"},
	{PermPostsDelete, "Menghapus tulisan sendiri", "Tulisan"},
	{PermPostsDeleteAny, "Menghapus tulisan siapa pun", "Tulisan"},
	{PermPostsPublish, "Menerbitkan dan menjadwalkan tulisan", "Tulisan"},

	{PermCategoriesManage, "Mengelola kategori", "Taksonomi"},
	{PermTagsManage, "Mengelola tag", "Taksonomi"},

	{PermPagesManage, "Mengelola halaman statis", "Halaman"},

	{PermMediaView, "Melihat pustaka media", "Media"},
	{PermMediaUpload, "Mengunggah media", "Media"},
	{PermMediaDelete, "Menghapus media", "Media"},

	{PermUsersView, "Melihat pengguna", "Pengguna"},
	{PermUsersCreate, "Menambah pengguna", "Pengguna"},
	{PermUsersEdit, "Mengedit pengguna", "Pengguna"},
	{PermUsersDelete, "Menghapus pengguna", "Pengguna"},
	{PermRolesManage, "Mengelola peran dan hak akses", "Pengguna"},

	{PermSettingsManage, "Mengubah pengaturan situs", "Sistem"},
	{PermActivityView, "Melihat log aktivitas", "Sistem"},
}
