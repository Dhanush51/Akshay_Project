package service

import "github.com/akshay/obe-backend/internal/domain"

// ownerFilter returns a paper filter scoped to the caller's ownership.
// Admins (principals) see every paper; teachers see only their own.
func ownerFilter(user domain.User, preloadQuestions, preloadTemplate bool) domain.PaperFilter {
	f := domain.PaperFilter{PreloadQuestions: preloadQuestions, PreloadTemplate: preloadTemplate}
	if !user.IsAdmin() {
		f.OwnerID = user.ID
	}
	return f
}
