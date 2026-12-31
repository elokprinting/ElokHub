package models

type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type Participant struct {
	ID              int64  `json:"id"`
	QRToken         string `json:"qr_token,omitempty"`
	FullName        string `json:"full_name"`
	Gender          string `json:"gender"`           // "L" | "P"
	ParticipantType string `json:"participant_type"` // "TIM_ELOK" | "PENDAMPING"
	ArrivalSlot     string `json:"arrival_slot"`     // "PAGI" | "SIANG" | "SORE"
	Division        string `json:"division"`
	RoleTitle       string `json:"role_title"`
	CommitteeNotes  string `json:"committee_notes,omitempty"`
	TableLabel      string `json:"table_label"`
	HallName        string `json:"hall_name"`
	HallFloor       string `json:"hall_floor"`
	RoomNumber      string `json:"room_number,omitempty"` // Urut 01-17
	RoomFloor       string `json:"room_floor,omitempty"`
	RoomNotes       string `json:"room_notes,omitempty"`
	ChildrenCount   int    `json:"children_count,omitempty"`
	IsStaying       bool   `json:"is_staying"`
	CreatedAt       string `json:"created_at,omitempty"`
	UpdatedAt       string `json:"updated_at,omitempty"`
}

type ParticipantLookupItem struct {
	ID               int64  `json:"id"`
	FullName         string `json:"full_name"`
	ParticipantType  string `json:"participant_type"`
	ArrivalSlot      string `json:"arrival_slot"`
	Division         string `json:"division"`
	RoleTitle        string `json:"role_title"`
	MorningCheckedIn bool   `json:"morning_checked_in"`
	NightCheckedIn   bool   `json:"night_checked_in"`
	// DeviceBound: the name is already registered on a phone and cannot be
	// claimed from the public list any more (LO can move it to a new device).
	DeviceBound bool `json:"device_bound"`
}

type Attendance struct {
	ID            int64  `json:"id"`
	ParticipantID int64  `json:"participant_id"`
	SessionCode   string `json:"session_code"` // "MORNING" | "NIGHT"
	CheckedInAt   string `json:"checked_in_at"`
	Method        string `json:"method"` // "SELF_QR" | "UNIQUE_QR" | "MANUAL_LO"
	CheckedBy     string `json:"checked_by"`
}

type RoomHandover struct {
	RoomNumber         string `json:"room_number"` // Urut 01-17
	PhysicalRoomNumber string `json:"physical_room_number"`
	BedType            string `json:"bed_type"`
	ChildrenCount      int    `json:"children_count"`
	Status             string `json:"status"` // "WAITING" | "HANDED_OVER" | "RETURNED"
	PickedUpByName     string `json:"picked_up_by_name"`
	PickedUpAt         string `json:"picked_up_at,omitempty"`
	ReturnedByName     string `json:"returned_by_name"`
	ReturnedAt         string `json:"returned_at,omitempty"`
	Notes              string `json:"notes"`
}

type RundownItem struct {
	ID            int64  `json:"id"`
	DayLabel      string `json:"day_label"`
	BlockName     string `json:"block_name"`
	StartTime     string `json:"start_time"`
	EndTime       string `json:"end_time"`
	DurationMins  int    `json:"duration_mins"`
	Title         string `json:"title"`
	PublicTitle   string `json:"public_title"`
	PICLabel      string `json:"pic_label"`
	DressCode     string `json:"dress_code"`
	IsPublic      bool   `json:"is_public"`
	SortOrder     int    `json:"sort_order"`
	IsActive      bool   `json:"is_active"`
	ExecStatus    string `json:"exec_status"`
	ActualStart   string `json:"actual_start"`
	ActualEnd     string `json:"actual_end"`
	CommitteeNote string `json:"committee_note"`
}

type AcaraChecklistItem struct {
	ID        int64  `json:"id"`
	Category  string `json:"category"`
	Title     string `json:"title"`
	PICName   string `json:"pic_name"`
	DueDate   string `json:"due_date"`
	IsDone    bool   `json:"is_done"`
	Notes     string `json:"notes"`
	SortOrder int    `json:"sort_order"`
	UpdatedAt string `json:"updated_at"`
}

type Photo struct {
	ID               int64          `json:"id"`
	FileName         string         `json:"file_name"`
	URL              string         `json:"url"`
	SourceType       string         `json:"source_type"` // "INSTAN_CAMERA" | "OFFICIAL_FG" | "UPLOAD"
	ParticipantID    *int64         `json:"participant_id,omitempty"`
	UploaderName     string         `json:"uploader_name"`
	UploaderDivision string         `json:"uploader_division"`
	Caption          string         `json:"caption"`
	Category         string         `json:"category"`
	IsFeatured       bool           `json:"is_featured"`
	IsApproved       bool           `json:"is_approved"`
	Reactions        map[string]int `json:"reactions,omitempty"`
	MyReaction       string         `json:"my_reaction,omitempty"`
	CreatedAt        string         `json:"created_at"`
	DeletedAt        string         `json:"deleted_at,omitempty"`
	DeletedBy        string         `json:"deleted_by,omitempty"`
}

type ParticipantNote struct {
	ID            int64  `json:"id"`
	ParticipantID int64  `json:"participant_id"`
	NoteType      string `json:"note_type"` // "SESSION_NOTE" | "RESOLUTION_2027"
	SessionRef    string `json:"session_ref"`
	Content       string `json:"content"`
	ShowOnWall    bool   `json:"show_on_wall"`
	UpdatedAt     string `json:"updated_at"`
}

type QuizQuestion struct {
	ID            int64  `json:"id"`
	SortOrder     int    `json:"sort_order"`
	QuestionText  string `json:"question_text"`
	OptionA       string `json:"option_a"`
	OptionB       string `json:"option_b"`
	OptionC       string `json:"option_c"`
	OptionD       string `json:"option_d"`
	CorrectOption string `json:"correct_option,omitempty"` // omitted in public payload while QUESTION_OPEN
	TimeLimitSec  int    `json:"time_limit_sec"`
	PointsBase    int    `json:"points_base"`
}

type TimerState struct {
	Status       string `json:"status"` // "STOPPED" | "RUNNING" | "PAUSED"
	SessionTitle string `json:"session_title"`
	PICLabel     string `json:"pic_label"`
	DurationSec  int    `json:"duration_sec"`
	RemainingSec int    `json:"remaining_sec"`
	EndsAtUnixMs int64  `json:"ends_at_unix_ms"`
	FlashCueText string `json:"flash_cue_text"`
	UpdatedAtMs  int64  `json:"updated_at_ms"`
}

type QuizLiveState struct {
	Status           string `json:"status"` // "IDLE" | "QUESTION_OPEN" | "ANSWER_REVEALED" | "LEADERBOARD"
	ActiveQuestionID int64  `json:"active_question_id"`
	OpenedAtUnixMs   int64  `json:"opened_at_unix_ms"`
	EndsAtUnixMs     int64  `json:"ends_at_unix_ms"`
}

type StageState struct {
	ScreenID            int    `json:"screen_id,omitempty"`    // 1..4 (Projector slot)
	ScreenLabel         string `json:"screen_label,omitempty"` // Custom operator label, e.g. "Utama · Slide"
	Blackout            bool   `json:"blackout,omitempty"`     // Temporarily darken projector screen
	Mode                string  `json:"mode"`                   // "WELCOME" | "RUNDOWN_DAY1" | "RUNDOWN_DAY2" | "LIVE_AGENDA" | "LAUNCHING" | "TIMER_FOCUS" | "PHOTO_WALL" | "QUIZ_LIVE" | "CUSTOM_SLIDE" | "PPT_SLIDE" | "VIDEO"
	LaunchStep          int     `json:"launch_step"`            // N .. 1, 0 (0 = Reveal!)
	LaunchKicker        string  `json:"launch_kicker"`
	LaunchPreTitle      string  `json:"launch_pre_title"`
	LaunchTitle         string  `json:"launch_title"`
	LaunchSubtitle      string  `json:"launch_subtitle"`
	LaunchLogoURL       string  `json:"launch_logo_url"`
	LaunchCountdownFrom int     `json:"launch_countdown_from"`
	CustomBadge         string  `json:"custom_badge"`
	CustomTitle         string  `json:"custom_title"`
	CustomSubtitle      string  `json:"custom_subtitle"`
	PPTDeckID           int64   `json:"ppt_deck_id"`
	PPTSlideNumber      int     `json:"ppt_slide_number"`
	VideoID             int64   `json:"video_id,omitempty"`
	VideoURL            string  `json:"video_url,omitempty"`
	VideoTitle          string  `json:"video_title,omitempty"`
	VideoStatus         string  `json:"video_status,omitempty"`       // "PAUSED" | "PLAYING"
	VideoPositionSec    float64 `json:"video_position_sec,omitempty"` // playback offset in seconds
	VideoStartedAtMs    int64   `json:"video_started_at_ms,omitempty"`
	VideoLoop           bool    `json:"video_loop,omitempty"`
	VideoMuted          bool    `json:"video_muted,omitempty"`
	VideoEndAction      string  `json:"video_end_action,omitempty"` // "HOLD" | "LOOP" | "WELCOME"
	VideoCommandSeq     int64   `json:"video_command_seq,omitempty"`
	BgPreset            string  `json:"bg_preset"`
	BgImageURL          string  `json:"bg_image_url"`
	BgOverlayAlpha      int     `json:"bg_overlay_alpha"`
	HideStageTimer      bool    `json:"hide_stage_timer"`
	UpdatedAtMs         int64   `json:"updated_at_ms"`
}

type StageVideo struct {
	ID           int64   `json:"id"`
	Title        string  `json:"title"`
	FileURL      string  `json:"file_url"`
	OriginalName string  `json:"original_name"`
	MimeType     string  `json:"mime_type"`
	FileSize     int64   `json:"file_size"`
	DurationSec  float64 `json:"duration_sec"`
	CreatedAt    string  `json:"created_at"`
}

type PPTDeck struct {
	ID           int64  `json:"id"`
	Title        string `json:"title"`
	OriginalName string `json:"original_name"`
	SlideCount   int    `json:"slide_count"`
	FolderName   string `json:"folder_name,omitempty"`
	ThemeBgURL   string `json:"theme_bg_url,omitempty"`
	ThemeAccent  string `json:"theme_accent,omitempty"`
	UploadedBy   string `json:"uploaded_by"`
	CreatedAt    string `json:"created_at"`
}

type PPTSlide struct {
	ID          int64    `json:"id"`
	DeckID      int64    `json:"deck_id"`
	SlideNumber int      `json:"slide_number"`
	Badge       string   `json:"badge"`
	Title       string   `json:"title"`
	Subtitle    string   `json:"subtitle"`
	Bullets     []string `json:"bullets"`
	Notes       string   `json:"notes,omitempty"`
	ImageURL    string   `json:"image_url"`
	LayoutHint  string   `json:"layout_hint"`
}

type LOContact struct {
	Name  string `json:"name"`
	Role  string `json:"role"`
	Phone string `json:"phone"`
}

type MaterialItem struct {
	ID           int64  `json:"id"`
	Title        string `json:"title"`
	Category     string `json:"category"` // "Materi Paparan" | "Panduan & Starter Pack" | "Video & Media" | "Dokumen Panitia"
	Description  string `json:"description"`
	ItemType     string `json:"item_type"` // "FILE" | "LINK"
	FileName     string `json:"file_name,omitempty"`
	OriginalName string `json:"original_name,omitempty"`
	MimeType     string `json:"mime_type,omitempty"`
	FileSize     int64  `json:"file_size"`
	DownloadURL  string `json:"download_url"`
	ExternalURL  string `json:"external_url,omitempty"`
	IsPublic     bool   `json:"is_public"`
	UploadedBy   string `json:"uploaded_by"`
	CreatedAt    string `json:"created_at"`
}

type VenuePin struct {
	ID         string  `json:"id"`
	Code       string  `json:"code"`
	Title      string  `json:"title"`
	Sub        string  `json:"sub"`
	Zone       string  `json:"zone"`
	TableLabel string  `json:"table_label"`
	X          float64 `json:"x"`
	Y          float64 `json:"y"`
	Z          float64 `json:"z"`
}

type VenueKitItem struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Part  string `json:"part"` // "shirt" | "pants" | "lanyard" | "shoes" | "bag"
}

type VenueSpace struct {
	ID           int64          `json:"id"`
	Name         string         `json:"name"`
	SourceType   string         `json:"source_type"` // "TEMPLATE" | "GLB" | "PHOTO"
	LayoutType   string         `json:"layout_type"` // "ushape" | "round" | "class"
	SeatCapacity int            `json:"seat_capacity"`
	FloorLabel   string         `json:"floor_label"`
	ModelURL     string         `json:"model_url"`
	PhotoURL     string         `json:"photo_url"`
	Pins         []VenuePin     `json:"pins"`
	KitItems     []VenueKitItem `json:"kit_items"`
	IsActive     bool           `json:"is_active"`
	CreatedAt    string         `json:"created_at,omitempty"`
	UpdatedAt    string         `json:"updated_at,omitempty"`
}

type AudioTrack struct {
	ID           int64   `json:"id"`
	Title        string  `json:"title"`
	Channel      string  `json:"channel"` // "BGM" | "SFX"
	Category     string  `json:"category"`
	FileURL      string  `json:"file_url"`
	OriginalName string  `json:"original_name"`
	MimeType     string  `json:"mime_type"`
	FileSize     int64   `json:"file_size"`
	DurationSec  float64 `json:"duration_sec"`
	TrimStartSec float64 `json:"trim_start_sec"`
	TrimEndSec   float64 `json:"trim_end_sec"`
	DefaultVol   float64 `json:"default_vol"`
	FadeInSec    float64 `json:"fade_in_sec"`
	FadeOutSec   float64 `json:"fade_out_sec"`
	LoopEnabled  bool    `json:"loop_enabled"`
	PlaybackRate float64 `json:"playback_rate"`
	Hotkey       string  `json:"hotkey"`
	CreatedAt    string  `json:"created_at,omitempty"`
	UpdatedAt    string  `json:"updated_at,omitempty"`
}

type PushLog struct {
	ID            int64  `json:"id"`
	Title         string `json:"title"`
	Body          string `json:"body"`
	TargetType    string `json:"target_type"`
	TargetValue   string `json:"target_value"`
	TargetLabel   string `json:"target_label"`
	SentBy        string `json:"sent_by"`
	PushTotal     int    `json:"push_total"`
	PushDelivered int    `json:"push_delivered"`
	PushFailed    int    `json:"push_failed"`
	CreatedAt     string `json:"created_at"`
}

type PhotoboothTemplate struct {
	ID          int64  `json:"id"`
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Subtitle    string `json:"subtitle"`
	Kind        string `json:"kind"`         // "BUILTIN_XPANSION" | "CUSTOM_OVERLAY" | "CUSTOM_BG"
	LayoutScope string `json:"layout_scope"` // "ALL" | "strip3" | "strip4" | "grid2x2"
	ImageURL    string `json:"image_url"`
	BorderStart string `json:"border_start"`
	BorderEnd   string `json:"border_end"`
	IsActive    bool   `json:"is_active"`
	IsDefault   bool   `json:"is_default"`
	SortOrder   int    `json:"sort_order"`
	CreatedAt   string `json:"created_at,omitempty"`
	UpdatedAt   string `json:"updated_at,omitempty"`
}

type HubThemeConfig struct {
	Preset      string `json:"preset"`       // xpansion_purple | emerald_gala | ocean_summit | executive_gold | crimson_prestige | monochrome_onyx | custom
	Primary     string `json:"primary"`      // #661190
	Secondary   string `json:"secondary"`    // #911CCB
	Accent      string `json:"accent"`       // #AF6CDA
	Deep        string `json:"deep"`         // #2B0942
	Gold        string `json:"gold"`         // #F5CB5C
	SurfaceBg   string `json:"surface_bg"`   // #F4F2FA
	DefaultMode string `json:"default_mode"` // "dark" | "light"
	LockMode    bool   `json:"lock_mode"`
}
