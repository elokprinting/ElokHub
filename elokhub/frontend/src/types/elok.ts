export interface APIResponse<T = any> {
  success: boolean
  message: string
  data: T
}

export interface RundownItem {
  id: number
  day_label: string
  block_name: string
  start_time: string
  end_time: string
  duration_mins: number
  title: string
  public_title: string
  pic_label: string
  dress_code: string
  is_public: boolean
  sort_order: number
  is_active: boolean
  exec_status?: 'PENDING' | 'RUNNING' | 'DONE' | 'SKIPPED'
  actual_start?: string
  actual_end?: string
  committee_note?: string
}

export interface AcaraChecklistItem {
  id: number
  category: string
  title: string
  pic_name: string
  due_date: string
  is_done: boolean
  notes: string
  sort_order: number
  updated_at?: string
}

export interface LOContact {
  name: string
  role: string
  phone: string
}

export interface TimerState {
  status: 'STOPPED' | 'RUNNING' | 'PAUSED'
  session_title: string
  pic_label: string
  duration_sec: number
  remaining_sec: number
  ends_at_unix_ms: number
  flash_cue_text: string
  updated_at_ms: number
}

export interface StageState {
  screen_id?: number
  screen_label?: string
  blackout?: boolean
  mode:
    | 'WELCOME'
    | 'RUNDOWN_DAY1'
    | 'RUNDOWN_DAY2'
    | 'LIVE_AGENDA'
    | 'LAUNCHING'
    | 'TIMER_FOCUS'
    | 'PHOTO_WALL'
    | 'QUIZ_LIVE'
    | 'CUSTOM_SLIDE'
    | 'PPT_SLIDE'
    | 'VIDEO'
  launch_step: number
  launch_kicker?: string
  launch_pre_title?: string
  launch_title?: string
  launch_subtitle?: string
  launch_logo_url?: string
  launch_countdown_from?: number
  custom_badge: string
  custom_title: string
  custom_subtitle: string
  ppt_deck_id?: number
  ppt_slide_number?: number
  video_id?: number
  video_url?: string
  video_title?: string
  video_status?: 'PAUSED' | 'PLAYING'
  video_position_sec?: number
  video_started_at_ms?: number
  video_loop?: boolean
  video_muted?: boolean
  video_end_action?: 'HOLD' | 'LOOP' | 'WELCOME'
  video_command_seq?: number
  bg_preset?: 'ROYAL_PURPLE' | 'IMPERIAL_GOLD' | 'GALA_NIGHT' | 'EMERALD_TECH' | 'CUSTOM_IMAGE'
  bg_image_url?: string
  bg_overlay_alpha?: number
  hide_stage_timer?: boolean
  updated_at_ms: number
}

export interface StageVideo {
  id: number
  title: string
  file_url: string
  original_name: string
  mime_type: string
  file_size: number
  duration_sec: number
  created_at: string
}

export interface PPTDeck {
  id: number
  title: string
  original_name: string
  slide_count: number
  theme_bg_url?: string
  theme_accent?: string
  uploaded_by: string
  created_at: string
}

export interface PPTSlide {
  id: number
  deck_id: number
  slide_number: number
  badge: string
  title: string
  subtitle: string
  bullets: string[]
  notes?: string
  image_url: string
  layout_hint: 'HERO' | 'CONTENT' | 'SPLIT_IMAGE' | 'FULL_IMAGE'
}

export interface HubThemeConfig {
  preset: string
  primary: string
  secondary: string
  accent: string
  deep: string
  gold: string
  surface_bg: string
  default_mode: 'dark' | 'light'
  lock_mode: boolean
}

export interface EventInfo {
  realtime_mode?: 'sse' | 'polling'
  event_title: string
  venue_name: string
  reveal_venue_name: boolean
  event_dates: string
  default_hall_name: string
  default_hall_floor: string
  prayer_location: string
  dining_location: string
  luggage_location: string
  checkout_info: string
  dresscode_day: string
  dresscode_night: string
  dresscode_sunday?: string
  dresscode_default_outfit?: 'pagi' | 'malam' | 'minggu'
  yel_yel_lyrics: string
  checkin_enabled: boolean
  active_checkin_session: 'MORNING' | 'NIGHT'
  room_reveal_enabled: boolean
  allow_participant_photo_upload: boolean
  allow_audience_wall_spotlight?: boolean
  wall_source_mode?: 'ALL' | 'FEATURED' | 'OFFICIAL_FG'
  wall_animation_style?: 'POLAROID_PILE' | 'MORPH_ZOOM' | 'PARALLAX_GLIDE' | 'POLAROID_DROP' | 'CASCADE_RISE'
  wall_interval_sec?: string | number
  wall_grid_limit?: string | number
  live_announcement: string
  gdrive_documentation_url: string
  contacts: LOContact[]
  rundown: RundownItem[]
  timer: TimerState
  stage?: StageState
  stage_screens?: Record<string, StageState>
  hub_theme?: HubThemeConfig
}

export interface ParticipantLookupItem {
  id: number
  full_name: string
  participant_type: 'TIM_ELOK' | 'PENDAMPING'
  arrival_slot: 'PAGI' | 'SIANG' | 'SORE'
  division: string
  role_title: string
  morning_checked_in: boolean
  night_checked_in: boolean
  /** Name already registered on a phone: cannot be claimed from the list again. */
  device_bound?: boolean
}

export interface RoomHandover {
  room_number: string
  physical_room_number: string
  bed_type: string
  children_count: number
  status: 'WAITING' | 'HANDED_OVER' | 'RETURNED'
  picked_up_by_name: string
  picked_up_at?: string
  returned_by_name: string
  returned_at?: string
  notes: string
}

export interface ParticipantPass {
  id: number
  qr_token: string
  full_name: string
  gender?: 'L' | 'P'
  participant_type: 'TIM_ELOK' | 'PENDAMPING'
  arrival_slot: 'PAGI' | 'SIANG' | 'SORE'
  division: string
  role_title: string
  committee_notes: string
  table_label: string
  hall_name: string
  hall_floor: string
  is_staying: boolean
  show_gajihub_reminder: boolean
  morning_checked_in: boolean
  morning_checked_in_at: string
  night_checked_in: boolean
  night_checked_in_at: string
  room_revealed: boolean
  room_number: string | null
  physical_room_number: string | null
  bed_type: string | null
  room_floor: string | null
  room_notes: string | null
  roommates: string[]
  room_children_count: number
  room_handover: RoomHandover | null
}

export type ReactionCode = 'FIRE' | 'HEART' | 'CLAP' | 'SPARKLE'

export interface PhotoItem {
  id: number
  file_name: string
  url: string
  source_type: string
  uploader_name: string
  uploader_division: string
  caption: string
  category: string
  is_featured: boolean
  is_approved: boolean
  reactions: Record<ReactionCode, number>
  my_reaction?: ReactionCode | ''
  created_at: string
  /** Set for photos uploaded by a participant (Kamera Instan). */
  participant_id?: number
  /** Set only for photos in the committee "Sampah" list. */
  deleted_at?: string
  deleted_by?: string
}

export interface PhotoboothTemplateItem {
  id: number
  slug: string
  name: string
  subtitle: string
  kind: 'BUILTIN_XPANSION' | 'CUSTOM_OVERLAY' | 'CUSTOM_BG'
  layout_scope: 'ALL' | 'strip3' | 'strip4' | 'grid2x2' | 'story1'
  image_url: string
  border_start: string
  border_end: string
  is_active: boolean
  is_default: boolean
  sort_order: number
  created_at?: string
  updated_at?: string
}

/** Committee QR screen payload: the code currently valid for /checkin?k=. */
export interface CheckinQRState {
  code: string
  checkin_path: string
  starts_at_ms: number
  expires_at_ms: number
  server_now_ms: number
  rotate_minutes: number
  grace_seconds: number
}

export interface MaterialItem {
  id: number
  title: string
  category: string
  description: string
  item_type: 'FILE' | 'LINK'
  file_name?: string
  original_name?: string
  mime_type?: string
  file_size: number
  download_url: string
  external_url?: string
  is_public: boolean
  uploaded_by: string
  created_at: string
}

export interface ParticipantNote {
  id: number
  participant_id: number
  note_type: 'SESSION_NOTE' | 'RESOLUTION_2027'
  session_ref: string
  content: string
  show_on_wall: boolean
  updated_at: string
}

export interface WallConfig {
  source_mode: 'ALL' | 'FEATURED' | 'OFFICIAL_FG'
  animation_style: 'POLAROID_PILE' | 'MORPH_ZOOM' | 'PARALLAX_GLIDE' | 'POLAROID_DROP' | 'CASCADE_RISE'
  interval_sec: number
  grid_limit: number
  allow_audience_spotlight: boolean
}

export interface WallSpotlightPayload {
  photo: {
    id: number
    url: string
    uploader_name: string
    uploader_division: string
    caption: string
    category: string
    created_at: string
  }
  triggered_by: string
  triggered_at_ms: number
}

export interface AdminResolutionItem {
  id: number
  participant_id: number
  participant_name: string
  division: string
  content: string
  show_on_wall: boolean
  updated_at: string
}

export interface QuizQuestion {
  id: number
  sort_order: number
  question_text: string
  option_a: string
  option_b: string
  option_c: string
  option_d: string
  correct_option?: 'A' | 'B' | 'C' | 'D'
  time_limit_sec: number
  points_base: number
}

export interface QuizLeaderboardRow {
  rank: number
  participant_id: number
  full_name: string
  division: string
  total_score: number
  correct_count: number
}

export interface QuizPayload {
  state: {
    status: 'IDLE' | 'QUESTION_OPEN' | 'ANSWER_REVEALED' | 'LEADERBOARD'
    active_question_id: number
    opened_at_unix_ms: number
    ends_at_unix_ms: number
  }
  active_question: QuizQuestion | null
  my_answer: string
  total_answers: number
  option_counts: Record<string, number>
  leaderboard: QuizLeaderboardRow[]
  /** Server clock at response time (ms since epoch). */
  server_now_ms?: number
}

export interface VenuePin {
  id: string
  code: string
  title: string
  sub: string
  zone: string
  table_label: string
  x: number
  y: number
  z: number
}

export type VenueKitPart = 'shirt' | 'pants' | 'lanyard' | 'shoes' | 'bag'

export interface VenueKitItem {
  id: string
  label: string
  part: VenueKitPart
}

export interface VenueSpace {
  id: number
  name: string
  source_type: 'TEMPLATE' | 'GLB' | 'PHOTO'
  layout_type: 'ushape' | 'round' | 'class'
  seat_capacity: number
  floor_label: string
  model_url: string
  photo_url: string
  pins: VenuePin[]
  kit_items: VenueKitItem[]
  is_active: boolean
  created_at?: string
  updated_at?: string
}

export interface VenueSeatingTable {
  table_label: string
  divisions: string[]
  members: string[]
}

export interface VenueHotelRoom {
  room_number: string
  floor_num: number
  locked: boolean
  physical_room_number?: string
  bed_type?: string
  children_count?: number
  status?: 'WAITING' | 'HANDED_OVER' | 'RETURNED'
  picked_up_by_name?: string
  is_mine?: boolean
  occupants?: string[]
  divisions?: string[]
}

export interface PublicVenue3DPayload {
  venue_name: string
  room_revealed: boolean
  total_participants: number
  total_rooms: number
  active_space: VenueSpace | null
  seating_tables: VenueSeatingTable[]
  hotel_rooms: VenueHotelRoom[]
  my_profile: {
    full_name: string
    division: string
    table_label: string
    room_number: string | null
  } | null
}

export type SynthSfxKey = 'countdown' | 'launching' | 'fanfare' | 'drumroll' | 'bell' | 'chime'

export interface AudioTrack {
  id: number
  title: string
  channel: 'BGM' | 'SFX'
  category: string
  file_url: string
  original_name: string
  mime_type: string
  file_size: number
  duration_sec: number
  trim_start_sec: number
  trim_end_sec: number
  default_vol: number
  fade_in_sec: number
  fade_out_sec: number
  loop_enabled: boolean
  playback_rate: number
  hotkey: string
  created_at?: string
  updated_at?: string
}

export interface AudioCuePayload {
  action:
    | 'play_bgm'
    | 'pause_bgm'
    | 'stop_bgm'
    | 'fade_all'
    | 'play_sfx'
    | 'play_synth'
    | 'duck'
    | 'master'
    | 'eq'
    | 'seek_bgm'
  track?: AudioTrack
  synth?: SynthSfxKey
  crossfade_sec?: number
  fade_sec?: number
  ducking?: boolean
  duck_level?: number
  master_vol?: number
  muted?: boolean
  bass?: number
  mid?: number
  treble?: number
  seek_sec?: number
}
