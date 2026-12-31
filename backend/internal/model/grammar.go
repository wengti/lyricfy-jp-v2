package model

import "time"

// GrammarTopic is one section of the grammar collection, such as "Past tense", with its entries.
type GrammarTopic struct {
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	Entries   []GrammarEntry `json:"entries"` // in position order; empty, not nil, when there are none
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
}

// GrammarEntry is one rule of a topic: a question and its answer, such as
// "るverb (ichidan)" and "た". Position is its place in the topic, counting from 1.
type GrammarEntry struct {
	ID        string    `json:"id"`
	Position  int       `json:"position"`
	Question  string    `json:"question"`
	Answer    string    `json:"answer"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
