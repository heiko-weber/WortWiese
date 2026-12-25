package vocabulary

type Entry struct {
	ID   string `json:"id" csv:"id"`
	Word string `json:"word" csv:"word"`
	Kind string `json:"kind" csv:"kind"`
}

type Metadata struct {
	SourceName     string `json:"source_name"`
	SourceURL      string `json:"source_url"`
	Language       string `json:"language"`
	Version        string `json:"version"`
	License        string `json:"license"`
	RetrievedAt    string `json:"retrieved_at"`
	EntryIDSchema  string `json:"entry_id_schema"`
	Reference      bool   `json:"reference"`
	ReferenceCount int    `json:"reference_count"`
	EntryCount     int    `json:"entry_count,omitempty"`
	ProcessingNote string `json:"processing_note,omitempty"`
}

type Vocabulary struct {
	Entries  []Entry
	Metadata Metadata
}
