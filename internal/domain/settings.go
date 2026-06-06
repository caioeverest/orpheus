package domain

// Display modes for the presenter/play split.
const (
	DisplayModeAuto   = "auto"
	DisplayModeSingle = "single"
	DisplayModeDual   = "dual"
)

// Selectable application icons (keys map to bundled PNGs).
const (
	IconChoiceDefault = "icon"
	IconChoiceV2      = "icon_v2"
)

// Supported UI locales.
const (
	LocaleEnglish    = "en"
	LocalePortuguese = "pt-BR"
)

type Settings struct {
	GapSeconds       int
	CountdownSeconds int
	PreloadCount     int
	// EndTrimSeconds ends a song this many seconds before the video's real end,
	// skipping the trailing dead space common in karaoke videos. 0 disables it.
	EndTrimSeconds int
	DisplayMode    string
	IconChoice     string
	Locale         string
}

func DefaultSettings() Settings {
	return Settings{
		GapSeconds:       20,
		CountdownSeconds: 10,
		PreloadCount:     3,
		EndTrimSeconds:   6,
		DisplayMode:      DisplayModeAuto,
		IconChoice:       IconChoiceDefault,
		Locale:           LocaleEnglish,
	}
}

// Validate clamps values into sane ranges and falls back to defaults for any
// invalid field, so a malformed row can never break the play loop.
func (s *Settings) Validate() {
	d := DefaultSettings()
	if s.GapSeconds < 0 {
		s.GapSeconds = d.GapSeconds
	}
	if s.CountdownSeconds < 0 || s.CountdownSeconds > s.GapSeconds {
		s.CountdownSeconds = min(d.CountdownSeconds, s.GapSeconds)
	}
	if s.PreloadCount < 0 {
		s.PreloadCount = d.PreloadCount
	}
	if s.EndTrimSeconds < 0 || s.EndTrimSeconds > 60 {
		s.EndTrimSeconds = d.EndTrimSeconds
	}
	switch s.DisplayMode {
	case DisplayModeAuto, DisplayModeSingle, DisplayModeDual:
	default:
		s.DisplayMode = d.DisplayMode
	}
	switch s.IconChoice {
	case IconChoiceDefault, IconChoiceV2:
	default:
		s.IconChoice = d.IconChoice
	}
	switch s.Locale {
	case LocaleEnglish, LocalePortuguese:
	default:
		s.Locale = d.Locale
	}
}
