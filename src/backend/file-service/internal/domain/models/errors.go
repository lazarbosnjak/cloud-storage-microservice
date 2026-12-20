package models

import "errors"

var (
	// Files
	ErrInvalidFileSize        = errors.New("file size must be greater than zero")
	ErrInvalidFileContentType = errors.New("file content type cannot be empty")
	ErrInvalidFileStorageKey  = errors.New("file storage key cannot be empty")
	ErrInvalidFileParent      = errors.New("parent folder not found or inaccessible")
	ErrDuplicateFileName      = errors.New("file with that name already exists")
	ErrInvalidFileID          = errors.New("file ID cannot be empty")
	ErrInvalidFileOwner       = errors.New("file owner cannot be empty")
	ErrInvalidFileName        = errors.New("file name cannot be empty")
	ErrFileStatusConflict     = errors.New("file status conflict")

	// Folders
	ErrInvalidFolderName   = errors.New("folder name cannot be empty")
	ErrInvalidFolderOwner  = errors.New("folder owner cannot be empty")
	ErrInvalidFolderParent = errors.New("parent folder not found or inaccessible")
	ErrInvalidFolderID     = errors.New("folder ID cannot be empty")

	// Repository
	ErrResourceNotFound    = errors.New("resource not found")
	ErrFileVersionConflict = errors.New("file version conflict")
	ErrFileAlreadyExists   = errors.New("file with the same name already exists")

	// Object
	ErrObjectNotFound   = errors.New("object not found")
	ErrUploadIncomplete = errors.New("upload not completed")

	// User
	ErrInsufficientStorage = errors.New("insufficient storage")
	ErrUserNotFound        = errors.New("user not found")
	ErrStorageUnavailable  = errors.New("user storage unavailable")
	ErrInvalidStorageUsage = errors.New("invalid storage usage")
)
