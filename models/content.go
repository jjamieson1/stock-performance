package models

import "time"

type Page struct {
	Title     string `json:"title"`
	Body      string `json:"body"`
	CreatedAt string `json:"created_at"`
	Category  string `json:"category"`
}

type MenuItem struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Order       int    `json:"order"`
}

type Menu struct {
	MenuItems []MenuItem `json:"menuItems"`
}

// Contentful Models - they get mapped to the above models for simplicity

type ContentfulItem struct {
	Metadata struct {
		Tags     []string `json:"tags"`
		Concepts []string `json:"concepts"`
	} `json:"metadata"`
	Sys struct {
		Space struct {
			Sys struct {
				Type     string `json:"type"`
				LinkType string `json:"link_type"`
				ID       string `json:"id"`
			} `json:"space"`
		} `json:"sys"`
		ID          string    `json:"id"`
		Type        string    `json:"type"`
		CreatedAt   time.Time `json:"created_at"`
		UpdatedAt   time.Time `json:"updated_at"`
		Environment struct {
			Sys struct {
				ID       string `json:"id"`
				Type     string `json:"type"`
				LinkType string `json:"link_type"`
			} `json:"environment"`
		} `json:"environment"`
		PublishedVersion int `json:"published_version"`
		Revision         int `json:"revision"`
		ContentType      struct {
			Sys struct {
				Type     string `json:"type"`
				LinkType string `json:"link_type"`
				ID       string `json:"id"`
			} `json:"contentType"`
		} `json:"contentType"`
		Locale string `json:"locale"`
	} `json:"sys"`
	Fields struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Order       int    `json:"order"`
	} `json:"fields"`
}

type ContentfulMenu struct {
	Sys   ContentfulItem   `json:"sys"`
	Total int              `json:"total"`
	Skip  int              `json:"skip"`
	Limit int              `json:"limit"`
	Items []ContentfulItem `json:"items"`
}
