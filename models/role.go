package models

import "time"

// Role groups permissions. A user may hold several roles.
type Role struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description *string   `json:"description"`
	IsSystem    bool      `json:"is_system"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Permissions      []Permission `json:"permissions,omitzero" model:"belongs_to_many"`
	PermissionsCount *int         `json:"permissions_count,omitzero" model:"count"`
	Users            []User       `json:"-" model:"belongs_to_many"`
	UsersCount       *int         `json:"users_count,omitzero" model:"count"`
}

// RoleDef describes a role the seeder creates.
type RoleDef struct {
	Slug        string
	Name        string
	Description string
	System      bool
	Permissions []string
}

// DefaultRoles are created by the seeder. Super Admin holds everything.
var DefaultRoles = []RoleDef{
	{
		Slug: SuperAdminSlug, Name: "Super Admin", System: true,
		Description: "Akses penuh ke seluruh sistem. Tidak dapat dibatasi.",
	},
	{
		Slug: "administrator", Name: "Administrator", System: true,
		Description: "Mengelola konten, pengguna, dan pengaturan situs.",
		Permissions: []string{
			PermAdminAccess,
			PermPostsView, PermPostsCreate, PermPostsEdit, PermPostsEditAny, PermPostsDelete, PermPostsDeleteAny, PermPostsPublish,
			PermCategoriesManage, PermTagsManage, PermPagesManage,
			PermMediaView, PermMediaUpload, PermMediaDelete,
			PermUsersView, PermUsersCreate, PermUsersEdit, PermUsersDelete,
			PermSettingsManage, PermActivityView,
		},
	},
	{
		Slug: "editor", Name: "Editor", System: true,
		Description: "Mengedit dan menerbitkan semua tulisan serta mengelola taksonomi.",
		Permissions: []string{
			PermAdminAccess,
			PermPostsView, PermPostsCreate, PermPostsEdit, PermPostsEditAny, PermPostsDelete, PermPostsDeleteAny, PermPostsPublish,
			PermCategoriesManage, PermTagsManage, PermPagesManage,
			PermMediaView, PermMediaUpload, PermMediaDelete,
		},
	},
	{
		Slug: "author", Name: "Penulis", System: true,
		Description: "Menulis dan menerbitkan tulisan miliknya sendiri.",
		Permissions: []string{
			PermAdminAccess,
			PermPostsCreate, PermPostsEdit, PermPostsDelete, PermPostsPublish,
			PermMediaView, PermMediaUpload,
		},
	},
	{
		Slug: "member", Name: "Anggota", System: true,
		Description: "Akun terdaftar tanpa akses ke area admin.",
	},
}
