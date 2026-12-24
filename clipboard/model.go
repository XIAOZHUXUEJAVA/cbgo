package clipboard

// ItemType identifies the kind of clipboard data represented by an Item.
type ItemType string

const (
	TextType  ItemType = "text"
	ImageType ItemType = "image"
	FileType  ItemType = "file"
)

// Item is the application-level representation of a clipboard history item.
// Platform adapters produce it, storage persists it, and Wails exposes it to
// the frontend. Keeping this model outside those adapters prevents the same
// record shape from being redefined in multiple layers.
type Item struct {
	ID         string   `json:"id"`
	Type       ItemType `json:"type"`
	Preview    string   `json:"preview"`
	Path       string   `json:"path,omitempty"`
	Paths      []string `json:"paths,omitempty"`
	Width      int      `json:"width,omitempty"`
	Height     int      `json:"height,omitempty"`
	Size       int64    `json:"size,omitempty"`
	Sequence   uint32   `json:"sequence"`
	CapturedAt string   `json:"capturedAt"`
	Favorite   bool     `json:"favorite"`
}
