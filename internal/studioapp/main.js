const STORAGE_LANGUAGE_KEY = "autosyncstudio.language";
const STORAGE_BACKEND_PREFS_KEY = "autosyncstudio.backendPrefs";
const DEFAULT_LANGUAGE = "ru";

const I18N = {
  ru: {
    document_title: "AutoSync Studio Multicam 2.0.16",
    app_title: "AutoSync Studio Multicam 2.0.16",
    hero_subtitle: "Новая версия проекта с фокусом на точный sync, а не на хрупкую магию.",
    tab_multicam: "Multicam",
    tab_backend: "Render Backend",
    multicam_subtitle: "Сначала надежно измеряем смещения всех камер относительно мастер-аудио, а уже потом строим точный рендер без скрытой магии.",
    backend_panel_subtitle: "Единый backend исполнения для multicam: локальный CPU, локальный GPU или удаленный ffmpeg-over-ip.",
    label_video_path: "Путь к видео",
    label_video_path_short: "Видео",
    label_audio_path: "Путь к мастер-аудио",
    label_audio_path_short: "Аудио",
    label_analyze_seconds: "Сколько секунд анализировать",
    label_analyze_short: "Сек. анализа",
    label_max_lag: "Максимальное окно поиска смещения",
    label_max_lag_short: "Макс. сдвиг",
    label_output_path: "Куда сохранить рендер",
    label_output_short: "Сохранить",
    label_crf: "CRF",
    label_crf_short: "Качество",
    label_preset: "Пресет кодирования",
    label_preset_short: "Скорость",
    backend_title: "Исполнитель рендера",
    label_execution_mode: "Где выполнять рендер",
    label_execution_short: "Mode",
    label_remote_client_path: "Путь к клиенту ffmpeg-over-ip",
    label_client_short: "Client",
    label_remote_address: "Адрес сервера",
    label_remote_address_short: "Address",
    label_remote_secret: "Общий секрет",
    label_remote_secret_short: "Secret",
    btn_cancel: "Отмена",
    label_master_audio: "Путь к мастер-аудио",
    label_master_audio_short: "Мастер",
    label_camera_paths: "Камеры, по одной на строку",
    label_camera_paths_short: "Камеры",
    label_aligned_dir: "Куда сохранить aligned-клипы",
    label_aligned_dir_short: "Сохранить",
    label_aligned_crf: "CRF для выровненных клипов",
    label_aligned_crf_short: "CRF",
    label_multicam_render_output: "Куда сохранить финальный multicam-рендер",
    label_final_short: "Сохранить",
    label_primary_camera: "Основная камера",
    label_primary_short: "Главная камера",
    label_shot_window: "Окно анализа плана, сек",
    label_shot_window_short: "Window",
    label_min_shot: "Минимальная длина плана, сек",
    label_min_shot_short: "Min Shot",
    multicam_backend_note: "Анализ и финальный multicam-рендер используют один и тот же backend.",
    btn_analyze_multicam: "Анализ",
    btn_export_commands: "Экспорт команд",
    btn_render_final: "Рендер",
    status_render_cancelled: "Рендер остановлен пользователем.",
    status_progress: "Прогресс",
    multicam_output_idle: "Здесь появятся результаты измерения смещений, экспортные команды и предпросмотр плана склеек.",
    multicam_note: "Это новая архитектура проекта: сначала надежная диагностика, затем точный рендер. Автомонтаж наращивается уже поверх корректной временной модели.",
    backend_output_idle: "Здесь отображаются статус встроенных компонентов и выбранная конфигурация backend.",
    browse_btn: "Обзор",
    placeholder_video_path: "C:\\Video\\camera.mp4",
    placeholder_audio_path: "C:\\Audio\\master.wav",
    placeholder_output_path: "C:\\Video\\out или C:\\Video\\result.mp4",
    placeholder_remote_client_path: "ffmpeg-over-ip-client",
    placeholder_remote_address: "127.0.0.1:5050",
    placeholder_remote_secret: "shared-secret",
    placeholder_camera_paths: "/path/to/cam1.mp4\n/path/to/cam2.mp4\n/path/to/cam3.mp4",
    placeholder_aligned_dir: "C:\\Video\\aligned или оставить пустым",
    placeholder_multicam_render_output: "C:\\Video\\out или C:\\Video\\multicam_04_28.mp4",
    system_http: "HTTP",
    system_ffmpeg_missing: "не найден",
    system_ffprobe_missing: "не найден",
    system_unavailable: "Системная информация недоступна",
    unit_seconds_short: "сек",
    unit_milliseconds_short: "мс",
    status_multicam_analyzing: "Считаю смещения по камерам...",
    status_multicam_exporting: "Готовлю ffmpeg-команды по камерам...",
    status_multicam_rendering: "Запускаю точный multicam-рендер...",
    label_delay: "Смещение",
    label_confidence: "Уверенность",
    label_video_duration: "Длительность видео",
    label_audio_duration: "Длительность аудио",
    label_render_complete: "Рендер завершен.",
    label_offset_used: "Использованное смещение",
    label_saved_to: "Сохранено в",
    label_elapsed: "Время выполнения",
    label_command: "Команда",
    label_camera: "Камера",
    label_duration: "Длительность",
    label_note: "Примечание",
    label_output: "Выходной файл",
    label_transcript_source: "Источник титров",
    label_strategy: "Стратегия",
    label_multicam_render_complete: "Multicam-рендер завершен.",
    label_timeline_duration: "Длительность таймлайна",
    label_shots: "Количество планов",
    label_render_segments: "Рендер-сегменты",
    label_reuse_summary: "Reuse",
    label_reused: "reuse",
    label_recalculated: "recalculated",
    label_shot_plan_preview: "Предпросмотр плана склеек",
    label_more_segments: "... и еще {count} сегментов",
    label_system_manifest: "Встроенные компоненты",
    label_unknown_request_error: "Неизвестная ошибка запроса",
    mode_cpu: "Локальный CPU",
    mode_gpu: "Локальный GPU",
    mode_remote: "Удаленный ffmpeg-over-ip",
  },
  en: {
    document_title: "AutoSync Studio Multicam 2.0.16",
    app_title: "AutoSync Studio Multicam 2.0.16",
    hero_subtitle: "A rebuilt version focused on exact sync instead of fragile automation.",
    tab_multicam: "Multicam",
    tab_backend: "Render Backend",
    multicam_subtitle: "First we measure every camera offset against the master audio honestly, and only then build an exact render without hidden magic.",
    backend_panel_subtitle: "A single execution backend for multicam analysis and rendering: local CPU, local GPU, or remote ffmpeg-over-ip.",
    label_video_path: "Video path",
    label_video_path_short: "Video",
    label_audio_path: "Master audio path",
    label_audio_path_short: "Audio",
    label_analyze_seconds: "Analysis length in seconds",
    label_analyze_short: "Analysis sec",
    label_max_lag: "Maximum offset search window",
    label_max_lag_short: "Max offset",
    label_output_path: "Output render path",
    label_output_short: "Save",
    label_crf: "CRF",
    label_crf_short: "Quality",
    label_preset: "Encoding preset",
    label_preset_short: "Speed",
    backend_title: "Execution backend",
    label_execution_mode: "Where to render",
    label_execution_short: "Mode",
    label_remote_client_path: "ffmpeg-over-ip client path",
    label_client_short: "Client",
    label_remote_address: "Server address",
    label_remote_address_short: "Address",
    label_remote_secret: "Shared secret",
    label_remote_secret_short: "Secret",
    btn_cancel: "Cancel",
    label_master_audio: "Master audio path",
    label_master_audio_short: "Master",
    label_camera_paths: "Camera files, one per line",
    label_camera_paths_short: "Cameras",
    label_aligned_dir: "Where to save aligned clips",
    label_aligned_dir_short: "Save",
    label_aligned_crf: "CRF for aligned clips",
    label_aligned_crf_short: "CRF",
    label_multicam_render_output: "Where to save the final multicam render",
    label_final_short: "Save",
    label_primary_camera: "Главная камера",
    label_primary_short: "Главная камера",
    label_shot_window: "Shot analysis window, sec",
    label_shot_window_short: "Window",
    label_min_shot: "Minimum shot length, sec",
    label_min_shot_short: "Min Shot",
    multicam_backend_note: "Analysis and final multicam rendering use the same backend.",
    btn_analyze_multicam: "Analyze",
    btn_export_commands: "Export commands",
    btn_render_final: "Render",
    status_render_cancelled: "Render cancelled by user.",
    status_progress: "Progress",
    multicam_output_idle: "Measured offsets, export commands, and shot plan preview will appear here.",
    multicam_note: "This is the new project architecture: reliable diagnosis first, exact rendering second. Auto-editing is layered on top of a correct time model.",
    backend_output_idle: "Bundled component status and the active backend configuration are shown here.",
    browse_btn: "Browse",
    placeholder_video_path: "C:\\Video\\camera.mp4",
    placeholder_audio_path: "C:\\Audio\\master.wav",
    placeholder_output_path: "C:\\Video\\out or C:\\Video\\result.mp4",
    placeholder_remote_client_path: "ffmpeg-over-ip-client",
    placeholder_remote_address: "127.0.0.1:5050",
    placeholder_remote_secret: "shared-secret",
    placeholder_camera_paths: "/path/to/cam1.mp4\n/path/to/cam2.mp4\n/path/to/cam3.mp4",
    placeholder_aligned_dir: "C:\\Video\\aligned or leave empty",
    placeholder_multicam_render_output: "C:\\Video\\out or C:\\Video\\multicam_04_28.mp4",
    system_http: "HTTP",
    system_ffmpeg_missing: "not found",
    system_ffprobe_missing: "not found",
    system_unavailable: "System info unavailable",
    unit_seconds_short: "sec",
    unit_milliseconds_short: "ms",
    status_multicam_analyzing: "Measuring camera offsets...",
    status_multicam_exporting: "Preparing ffmpeg camera commands...",
    status_multicam_rendering: "Starting exact multicam render...",
    label_delay: "Delay",
    label_confidence: "Confidence",
    label_video_duration: "Video duration",
    label_audio_duration: "Audio duration",
    label_render_complete: "Render complete.",
    label_offset_used: "Offset used",
    label_saved_to: "Saved to",
    label_elapsed: "Elapsed",
    label_command: "Command",
    label_camera: "Camera",
    label_duration: "Duration",
    label_note: "Note",
    label_output: "Output",
    label_transcript_source: "Captions source",
    label_strategy: "Strategy",
    label_multicam_render_complete: "Multicam render complete.",
    label_timeline_duration: "Timeline duration",
    label_shots: "Shots",
    label_render_segments: "Render segments",
    label_reuse_summary: "Reuse",
    label_reused: "reused",
    label_recalculated: "recalculated",
    label_shot_plan_preview: "Shot plan preview",
    label_more_segments: "... and {count} more segments",
    label_system_manifest: "Bundled components",
    label_unknown_request_error: "Unknown request error",
    mode_cpu: "Local CPU",
    mode_gpu: "Local GPU",
    mode_remote: "Remote ffmpeg-over-ip",
  },
};

Object.assign(I18N.ru, {
  document_title: "AutoSync Studio Multicam",
  app_title: "AutoSync Studio Multicam",
  label_primary_camera: "Основная камера",
  label_primary_short: "Основная камера",
  label_preview_short: "Превью",
  preview_full: "Весь файл",
  preview_2min: "2 минуты",
  preview_5min: "5 минут",
  preview_cut_4min: "Склейка частей ±2 мин",
  quality_very_high: "Очень высокое",
  quality_high: "Высокое",
  quality_balance: "Баланс",
  quality_fast_test: "Быстрый тест",
  label_edit_mode_short: "Режим",
  edit_mode_ai: "Smart AI",
  label_analysis_settings: "Параметры анализа",
  label_ai_settings: "AI настройки",
  toggle_show: "Показать",
  toggle_hide: "Скрыть",
  label_assembly_ai_short: "AssemblyAI",
  label_ai_provider_short: "AI",
  ai_provider_off: "Без AI",
  label_ai_key_short: "AI Key",
  label_ai_prompt_short: "AI Prompt",
  placeholder_assembly_ai_key: "AssemblyAI API key",
  placeholder_ai_prompt: "Найди эмоционально сильные хайлайты и полезные шортсы",
  multicam_camera: "Камера",
  multicam_part: "Часть",
  multicam_add_part: "+ Добавить часть",
  multicam_remove_part: "Удалить",
  multicam_move_up: "Вверх",
  multicam_move_down: "Вниз",
  multicam_standard_source: "Обычная",
  multicam_horizontal_dual: "Горизонтальная 2 спикера",
  multicam_source_type: "Тип",
  multicam_left_speaker: "Слева",
  multicam_right_speaker: "Справа",
  multicam_speaker_a: "Спикер A",
  multicam_speaker_b: "Спикер B",
  multicam_no_parts: "Пусто",
  multicam_parts_count_one: "{count} часть",
  multicam_parts_count_many: "{count} части",
  multicam_parts_count_other: "{count} частей",
  multicam_virtual_roles_note: "Cam 3 использует только left/right close и тот же sync исходной камеры.",
  multicam_role_standard: "standard",
  multicam_role_left: "left-close",
  multicam_role_right: "right-close",
  multicam_role_wide: "wide",
  label_master_mode_short: "Источник",
  master_mode_external: "External master",
  master_mode_micmix: "Mic Mix",
  label_mic_audio_short: "Микрофоны",
  placeholder_mic_audio_paths: "C:\\Audio\\speaker_1.wav\nC:\\Audio\\speaker_2.wav",
  btn_prepare_mic_mix: "Собрать Mic Mix",
  status_mic_mix_preparing: "Собираю мастер-звук из микрофонов...",
  label_mic_mix_complete: "Mic Mix готов.",
  label_reference_mic: "Опорный микрофон",
  label_mix_mode: "Режим микса",
  label_mic_mix_plan: "Mic Mix plan",
  mic_mix_note: "Mic Mix создает audio_mix\\mic_master.wav и затем использует его как обычный master audio.",
});

Object.assign(I18N.en, {
  document_title: "AutoSync Studio Multicam",
  app_title: "AutoSync Studio Multicam",
  label_primary_camera: "Primary camera",
  label_primary_short: "Primary camera",
  label_preview_short: "Preview",
  preview_full: "Whole file",
  preview_2min: "2 minutes",
  preview_5min: "5 minutes",
  preview_cut_4min: "Part cut ±2 min",
  quality_very_high: "Very high",
  quality_high: "High",
  quality_balance: "Balanced",
  quality_fast_test: "Fast test",
  label_edit_mode_short: "Mode",
  edit_mode_ai: "Smart AI",
  label_analysis_settings: "Analysis settings",
  label_ai_settings: "AI settings",
  toggle_show: "Show",
  toggle_hide: "Hide",
  label_assembly_ai_short: "AssemblyAI",
  label_ai_provider_short: "AI",
  ai_provider_off: "Off",
  label_ai_key_short: "AI Key",
  label_ai_prompt_short: "AI Prompt",
  placeholder_assembly_ai_key: "AssemblyAI API key",
  placeholder_ai_prompt: "Find emotionally strong highlights and useful short clips",
  multicam_camera: "Camera",
  multicam_part: "Part",
  multicam_add_part: "+ Add part",
  multicam_remove_part: "Remove",
  multicam_move_up: "Up",
  multicam_move_down: "Down",
  multicam_standard_source: "Standard",
  multicam_horizontal_dual: "Horizontal dual speaker",
  multicam_source_type: "Source",
  multicam_left_speaker: "Left",
  multicam_right_speaker: "Right",
  multicam_speaker_a: "Speaker A",
  multicam_speaker_b: "Speaker B",
  multicam_no_parts: "Empty",
  multicam_parts_count_one: "{count} part",
  multicam_parts_count_many: "{count} parts",
  multicam_parts_count_other: "{count} parts",
  multicam_virtual_roles_note: "Cam 3 uses only left/right close and reuses the same source sync.",
  multicam_role_standard: "standard",
  multicam_role_left: "left-close",
  multicam_role_right: "right-close",
  multicam_role_wide: "wide",
  label_master_mode_short: "Source",
  master_mode_external: "External master",
  master_mode_micmix: "Mic Mix",
  label_mic_audio_short: "Microphones",
  placeholder_mic_audio_paths: "C:\\Audio\\speaker_1.wav\nC:\\Audio\\speaker_2.wav",
  btn_prepare_mic_mix: "Prepare Mic Mix",
  status_mic_mix_preparing: "Preparing master audio from microphones...",
  label_mic_mix_complete: "Mic Mix complete.",
  label_reference_mic: "Reference microphone",
  label_mix_mode: "Mix mode",
  label_mic_mix_plan: "Mic Mix plan",
  mic_mix_note: "Mic Mix creates audio_mix\\mic_master.wav and then uses it as normal master audio.",
});

const multicamOutput = document.getElementById("multicamOutput");
const backendOutput = document.getElementById("backendOutput");
const langRuBtn = document.getElementById("langRuBtn");
const langEnBtn = document.getElementById("langEnBtn");
const tabs = ["Multicam", "Backend"];

let currentLanguage = loadLanguage();
let lastDelaySeconds = null;
let lastMulticamResult = null;
let currentTab = "Multicam";
let activeRenderOutput = null;
let currentSystemDisplayName = "";
let lastBackendStatus = null;
let lastRemoteToolsStatus = null;
let remoteToolsAutoUpdateInFlight = false;
let remoteToolsAutoUpdateAttemptedVersion = "";
let multicamTrackState = [];
let lastAutofilledMulticamOutputPath = "";

Object.assign(I18N.ru, {
  pyannote_section_note: "Local PyAnnote test does not affect final render yet.",
  label_pyannote_python: "Python",
  label_pyannote_token: "HF Token",
  label_pyannote_device: "Device",
  label_pyannote_window: "Window",
  placeholder_pyannote_python: "C:\\path\\to\\venv\\Scripts\\python.exe",
  placeholder_pyannote_token: "hf_...",
  pyannote_device_auto: "auto",
  pyannote_device_cpu: "cpu",
  pyannote_device_cuda: "cuda",
  pyannote_test_2m: "2 minutes",
  pyannote_test_5m: "5 minutes",
  pyannote_test_cuts4m: "Cut +/-4 min",
  btn_test_pyannote: "Test PyAnnote",
});

Object.assign(I18N.ru, {
  confirm_multicam_preview_render: "Budet sdelan tolko preview-render multicam na {seconds}. Prodolzhit?",
  label_preview_render: "Preview render",
  label_offsets_source_cached: "Offsets reused from the last Analyze",
  label_offsets_source_fresh: "Offsets recalculated during Render",
  btn_check_backend: "Проверить соединение",
  backend_status_mode: "Режим",
  backend_status_client: "Клиент",
  backend_status_server: "Сервер",
  backend_status_idle: "Здесь можно проверить доступность render backend до запуска рендера.",
  backend_status_checking: "Проверяю backend...",
  backend_status_ready: "Remote backend готов к работе.",
  backend_status_needs_attention: "Remote backend требует внимания.",
  backend_status_local_ready: "Локальный backend готов к работе.",
  backend_status_mode_cpu: "Локальный CPU",
  backend_status_mode_gpu: "Локальный GPU",
  backend_status_mode_remote: "Удаленный ffmpeg-over-ip",
  backend_status_not_checked: "Не проверено",
});

Object.assign(I18N.en, {
  confirm_multicam_preview_render: "This will render only a multicam preview for {seconds}. Continue?",
  label_preview_render: "Preview render",
  label_offsets_source_cached: "Offsets reused from the last Analyze",
  label_offsets_source_fresh: "Offsets recalculated during Render",
  btn_check_backend: "Check connection",
  backend_status_mode: "Mode",
  backend_status_client: "Client",
  backend_status_server: "Server",
  backend_status_idle: "Check render backend availability before starting a render.",
  backend_status_checking: "Checking backend...",
  backend_status_ready: "Remote backend is ready.",
  backend_status_needs_attention: "Remote backend needs attention.",
  backend_status_local_ready: "Local backend is ready.",
  backend_status_mode_cpu: "Local CPU",
  backend_status_mode_gpu: "Local GPU",
  backend_status_mode_remote: "Remote ffmpeg-over-ip",
  backend_status_not_checked: "Not checked",
  pyannote_section_note: "Local PyAnnote test does not affect final render yet.",
  label_pyannote_python: "Python",
  label_pyannote_token: "HF Token",
  label_pyannote_device: "Device",
  label_pyannote_window: "Window",
  placeholder_pyannote_python: "C:\\path\\to\\venv\\Scripts\\python.exe",
  placeholder_pyannote_token: "hf_...",
  pyannote_device_auto: "auto",
  pyannote_device_cpu: "cpu",
  pyannote_device_cuda: "cuda",
  pyannote_test_2m: "2 minutes",
  pyannote_test_5m: "5 minutes",
  pyannote_test_cuts4m: "Cut +/-4 min",
  btn_test_pyannote: "Test PyAnnote",
});

Object.assign(I18N.ru, {
  multicam_project_autofill_done: "Проект найден: {root}",
  multicam_project_autofill_missing: "Не нашел рядом с мастер-аудио папки Cam_1/Cam_2/Cam_3. Камеры оставлены как есть.",
  multicam_project_autofill_camera: "{camera}: {folder} ({count})",
  multicam_project_autofill_camera_missing: "{camera}: папка не найдена",
  multicam_project_autofill_output: "Out: {path}",
});

Object.assign(I18N.en, {
  multicam_project_autofill_done: "Project found: {root}",
  multicam_project_autofill_missing: "No Cam_1/Cam_2/Cam_3 folders were found near the master audio. Camera folders were left unchanged.",
  multicam_project_autofill_camera: "{camera}: {folder} ({count})",
  multicam_project_autofill_camera_missing: "{camera}: folder not found",
  multicam_project_autofill_output: "Out: {path}",
});

Object.assign(I18N.ru, {
    btn_update_remote_tools: "Повторить проверку",
    remote_tools_idle: "ffmpeg-over-ip tools управляются автоматически. Локальный рендер не зависит от этой проверки.",
    remote_tools_checking: "Проверяю ffmpeg-over-ip tools...",
    remote_tools_updating: "Обновляю ffmpeg-over-ip tools в фоне...",
    remote_tools_ready: "Активная версия ffmpeg-over-ip: {installed}.",
    remote_tools_update_available: "Активна {installed}. Доступна новая версия {available}.",
    remote_tools_updated: "ffmpeg-over-ip обновлён до {installed}.",
    remote_tools_error: "Не удалось проверить или обновить ffmpeg-over-ip tools.",
});

Object.assign(I18N.en, {
    btn_update_remote_tools: "Retry check",
    remote_tools_idle: "ffmpeg-over-ip tools are managed automatically. Local rendering does not depend on this check.",
    remote_tools_checking: "Checking ffmpeg-over-ip tools...",
    remote_tools_updating: "Updating ffmpeg-over-ip tools in the background...",
    remote_tools_ready: "Active ffmpeg-over-ip version: {installed}.",
    remote_tools_update_available: "Active version {installed}. New version {available} is available.",
    remote_tools_updated: "ffmpeg-over-ip updated to {installed}.",
    remote_tools_error: "Unable to check or update ffmpeg-over-ip tools.",
});

Object.assign(I18N.ru, {
  multicam_camera_1: "Камера 1",
  multicam_camera_2: "Камера 2",
  multicam_camera_3: "Камера 3",
  multicam_folder: "Папка",
  multicam_found_parts: "Найдено частей: {count}",
  multicam_folder_summary: "Файлы в папке: {count}",
  multicam_folder_empty: "Папка не выбрана или видео не найдены.",
  multicam_no_parts_found: "Видео в папке пока не найдены.",
  multicam_details: "Дополнительно",
  multicam_auto_mode: "Автоопределение включено",
  multicam_mapping_label: "Автоопределение",
  multicam_auto_mapping_pending: "Стороны спикеров будут определены после анализа.",
  multicam_auto_mapping_detected: "{left} слева, {right} справа ({confidence})",
  multicam_auto_mapping_low: "Стороны определены неуверенно, Cam 3 будет отключена и останутся только Камера 1/2.",
  multicam_swap_sides: "Поменять стороны",
  multicam_source_type: "Тип",
  multicam_standard_source: "Обычная",
  multicam_horizontal_dual: "Горизонтальная 2 спикера",
  multicam_speaker_a: "Спикер A",
  multicam_speaker_b: "Спикер B",
  multicam_virtual_roles_note: "Cam 3 использует только left/right close и тот же sync исходной камеры.",
  multicam_role_standard: "standard",
  multicam_role_left: "left-close",
  multicam_role_right: "right-close",
  multicam_role_wide: "wide",
});

Object.assign(I18N.en, {
  multicam_camera_1: "Camera 1",
  multicam_camera_2: "Camera 2",
  multicam_camera_3: "Camera 3",
  multicam_folder: "Folder",
  multicam_found_parts: "Parts found: {count}",
  multicam_folder_summary: "Files in folder: {count}",
  multicam_folder_empty: "No folder selected or no supported video files found.",
  multicam_no_parts_found: "No supported video files found in this folder.",
  multicam_details: "Details",
  multicam_auto_mode: "Automatic detection enabled",
  multicam_mapping_label: "Auto mapping",
  multicam_auto_mapping_pending: "Speaker sides will be detected after analysis.",
  multicam_auto_mapping_detected: "{left} on the left, {right} on the right ({confidence})",
  multicam_auto_mapping_low: "Speaker sides are uncertain, Cam 3 will be disabled and only Camera 1/2 will be used.",
  multicam_swap_sides: "Swap sides",
  multicam_source_type: "Type",
  multicam_standard_source: "Standard",
  multicam_horizontal_dual: "Horizontal dual speaker",
  multicam_speaker_a: "Speaker A",
  multicam_speaker_b: "Speaker B",
  multicam_virtual_roles_note: "Cam 3 uses only left/right close and reuses the same source sync.",
  multicam_role_standard: "standard",
  multicam_role_left: "left-close",
  multicam_role_right: "right-close",
  multicam_role_wide: "wide",
});

function normalizeComparablePath(value) {
  return String(value || "").trim().replace(/\//g, "\\").toLowerCase();
}

const MULTICAM_PROJECT_CAMERA_FOLDERS = {
  1: ["Cam_1", "Cam1", "Camera_1", "Camera1", "cam_1", "cam1"],
  2: ["Cam_2", "Cam2", "Camera_2", "Camera2", "cam_2", "cam2"],
  3: ["Cam_3", "Cam3", "Camera_3", "Camera3", "cam_3", "cam3"],
};
const MULTICAM_PROJECT_OUTPUT_FOLDERS = ["Out", "out", "Output", "output", "Render", "render"];

function normalizeProjectPath(value) {
  return String(value || "").trim().replace(/\//g, "\\").replace(/\\+$/, "");
}

function pathDirectory(value) {
  const normalized = normalizeProjectPath(value);
  const index = normalized.lastIndexOf("\\");
  return index > 0 ? normalized.slice(0, index) : "";
}

function pathJoin(base, ...parts) {
  const root = normalizeProjectPath(base);
  const tail = parts
    .map((part) => String(part || "").replace(/^[\\/]+|[\\/]+$/g, ""))
    .filter(Boolean)
    .join("\\");
  return tail ? `${root}\\${tail}` : root;
}

function multicamDateStamp(date = new Date()) {
  const month = String(date.getMonth() + 1).padStart(2, "0");
  const day = String(date.getDate()).padStart(2, "0");
  return `${month}_${day}`;
}

function defaultMulticamOutputName(date = new Date()) {
  return `multicam_${multicamDateStamp(date)}.mp4`;
}

async function nextAvailableMulticamOutputPath(outDir) {
  const normalizedOutDir = normalizeProjectPath(outDir);
  const baseName = `multicam_${multicamDateStamp()}`;
  const first = pathJoin(normalizedOutDir, `${baseName}.mp4`);
  try {
    if (!(await pathExists(first))) {
      return first;
    }
  } catch (_) {
    return first;
  }
  for (let index = 1; index < 1000; index += 1) {
    const candidate = pathJoin(normalizedOutDir, `${baseName}_${String(index).padStart(3, "0")}.mp4`);
    try {
      if (!(await pathExists(candidate))) {
        return candidate;
      }
    } catch (_) {
      return candidate;
    }
  }
  return pathJoin(normalizedOutDir, `${baseName}_${Date.now()}.mp4`);
}

function uniqueProjectPaths(paths) {
  const seen = new Set();
  return paths.filter((path) => {
    const key = normalizeComparablePath(path);
    if (!key || seen.has(key)) {
      return false;
    }
    seen.add(key);
    return true;
  });
}

async function firstExistingProjectPath(paths) {
  for (const path of uniqueProjectPaths(paths)) {
    try {
      if (await pathExists(path)) {
        return path;
      }
    } catch (_) {
      // Keep auto-detection best-effort; manual folder picking remains available.
    }
  }
  return "";
}

async function findCameraFolderInProject(root, slot) {
  const names = MULTICAM_PROJECT_CAMERA_FOLDERS[slot] || [];
  return firstExistingProjectPath(names.map((name) => pathJoin(root, name)));
}

async function detectMulticamProjectRoot(masterAudioPath) {
  const audioDir = pathDirectory(masterAudioPath);
  const candidates = uniqueProjectPaths([audioDir, pathDirectory(audioDir)]);
  for (const root of candidates) {
    const hasCameraFolder = await firstExistingProjectPath(
      Object.values(MULTICAM_PROJECT_CAMERA_FOLDERS)
        .flat()
        .map((name) => pathJoin(root, name)),
    );
    if (hasCameraFolder) {
      return { root, found: true };
    }
  }
  return { root: audioDir, found: false };
}

function previewLabel(seconds, mode = "") {
  if (mode === "cuts") {
    return t("preview_cut_4min");
  }
  if (seconds === 120) {
    return t("preview_2min");
  }
  if (seconds === 300) {
    return t("preview_5min");
  }
  return `${seconds} ${t("unit_seconds_short")}`;
}

function confirmPreviewRender(seconds, mode) {
  void seconds;
  void mode;
  return true;
}

function loadLanguage() {
  const saved = localStorage.getItem(STORAGE_LANGUAGE_KEY);
  return saved && I18N[saved] ? saved : DEFAULT_LANGUAGE;
}

function loadBackendPrefs() {
  try {
    return JSON.parse(localStorage.getItem(STORAGE_BACKEND_PREFS_KEY) || "{}");
  } catch (_) {
    return {};
  }
}

function t(key, replacements = {}) {
  const dict = I18N[currentLanguage] || I18N[DEFAULT_LANGUAGE];
  let template = dict[key] ?? I18N[DEFAULT_LANGUAGE][key] ?? key;
  Object.entries(replacements).forEach(([name, value]) => {
    template = template.replaceAll(`{${name}}`, String(value));
  });
  return template;
}

function setNodeText(selector, text) {
  const node = typeof selector === "string" ? document.querySelector(selector) : selector;
  if (node) {
    node.textContent = text;
  }
}

function updateTitleFromState() {
  const displayName = currentSystemDisplayName || t("app_title");
  document.title = displayName;
  setNodeText("#appTitle", displayName);
}

function setSelectOptionText(selectId, labelsByValue) {
  const select = document.getElementById(selectId);
  if (!select) {
    return;
  }
  Array.from(select.options).forEach((option) => {
    if (Object.prototype.hasOwnProperty.call(labelsByValue, option.value)) {
      option.textContent = labelsByValue[option.value];
    }
  });
}

function configureDetailsSummary(details, labelText) {
  if (!details) {
    return;
  }
  const summary = details.querySelector("summary");
  if (!summary) {
    return;
  }

  let labelNode = summary.querySelector(".advanced-toggle-label");
  if (!labelNode) {
    labelNode = Array.from(summary.children).find((node) => (
      node.tagName === "SPAN" && !node.classList.contains("advanced-toggle-state")
    ));
    if (labelNode) {
      labelNode.classList.add("advanced-toggle-label");
    } else {
      const existingText = summary.textContent.trim();
      summary.textContent = "";
      labelNode = document.createElement("span");
      labelNode.className = "advanced-toggle-label";
      labelNode.textContent = existingText;
      summary.appendChild(labelNode);
    }
  }
  labelNode.textContent = labelText;

  let stateNode = summary.querySelector(".advanced-toggle-state");
  if (!stateNode) {
    stateNode = document.createElement("span");
    stateNode.className = "advanced-toggle-state";
    summary.appendChild(stateNode);
  }
  stateNode.textContent = details.open ? t("toggle_hide") : t("toggle_show");

  if (!details.dataset.toggleBound) {
    details.addEventListener("toggle", () => {
      stateNode.textContent = details.open ? t("toggle_hide") : t("toggle_show");
    });
    details.dataset.toggleBound = "true";
  }
}

function normalizeSyncLayout() {
  const qualityGroup = document.querySelector("#crf")?.closest(".input-group");
  const speedGroup = document.querySelector("#preset")?.closest(".input-group");
  const previewGroup = document.querySelector("#previewMode")?.closest(".input-group");
  const optionsGrid = qualityGroup?.parentElement;

  if (
    !qualityGroup ||
    !speedGroup ||
    !previewGroup ||
    !optionsGrid ||
    !optionsGrid.classList.contains("options-grid")
  ) {
    return;
  }

  if (!optionsGrid.dataset.normalized) {
    optionsGrid.replaceWith(qualityGroup, speedGroup, previewGroup);
    optionsGrid.dataset.normalized = "true";
  }
}

function applyStaticLabels() {
  setNodeText("#analysisSettingsLabel", t("label_analysis_settings"));
  setNodeText("#analyzeSecondsLabel", t("label_analyze_short"));
  setNodeText("#maxLagSecondsLabel", t("label_max_lag_short"));

  setNodeText(document.querySelector("#previewMode")?.closest(".input-group")?.querySelector(".input-prefix"), t("label_preview_short"));
  setNodeText(document.querySelector("#multicamPreviewMode")?.closest(".input-group")?.querySelector(".input-prefix"), t("label_preview_short"));
  setNodeText(document.querySelector("#assemblyAiKey")?.closest(".input-group")?.querySelector(".input-prefix"), t("label_assembly_ai_short"));

  const assemblyAiKeyNode = document.getElementById("assemblyAiKey");
  if (assemblyAiKeyNode) {
    assemblyAiKeyNode.setAttribute("placeholder", t("placeholder_assembly_ai_key"));
  }
  configureDetailsSummary(document.querySelector("#viewBackend .advanced-toggle"), t("label_ai_settings"));

  setSelectOptionText("previewMode", {
    0: t("preview_full"),
    120: t("preview_2min"),
    300: t("preview_5min"),
  });
setSelectOptionText("multicamPreviewMode", {
  0: t("preview_full"),
  120: t("preview_2min"),
  300: t("preview_5min"),
  cuts: t("preview_cut_4min"),
});
  setSelectOptionText("multicamCrf", {
    16: t("quality_very_high"),
    18: t("quality_high"),
    20: t("quality_balance"),
    24: t("quality_fast_test"),
  });
  setSelectOptionText("masterAudioMode", {
    external: t("master_mode_external"),
    micmix: t("master_mode_micmix"),
  });
}

function setLanguage(language) {
  if (!I18N[language]) {
    return;
  }
  currentLanguage = language;
  localStorage.setItem(STORAGE_LANGUAGE_KEY, language);
  document.documentElement.lang = language;

  document.querySelectorAll("[data-i18n]").forEach((node) => {
    node.textContent = t(node.dataset.i18n);
  });

  document.querySelectorAll("[data-i18n-placeholder]").forEach((node) => {
    node.setAttribute("placeholder", t(node.dataset.i18nPlaceholder));
  });

  document.querySelectorAll("[data-i18n-option]").forEach((node) => {
    node.textContent = t(node.dataset.i18nOption);
  });

  applyStaticLabels();
  updateTitleFromState();
  langRuBtn.classList.toggle("active", language === "ru");
  langEnBtn.classList.toggle("active", language === "en");
  if (lastBackendStatus) {
    applyBackendStatus(lastBackendStatus);
  } else {
    resetBackendStatusCards();
  }
  ensureRemoteToolsUI();
  if (lastRemoteToolsStatus) {
    applyRemoteToolsStatus(lastRemoteToolsStatus);
  }
  renderMulticamTrackCards();
}

function switchTab(tabName) {
  currentTab = tabName;
  tabs.forEach((tab) => {
    document.getElementById(`tab${tab}Btn`).classList.toggle("active", tab === tabName);
    document.getElementById(`view${tab}`).classList.toggle("active", tab === tabName);
  });
  multicamOutput.classList.toggle("active", tabName === "Multicam");
  backendOutput.classList.toggle("active", tabName === "Backend");
  if (tabName === "Backend") {
    loadRemoteToolsStatus(false, true);
  }
}

async function request(url, payload) {
  const response = await fetch(url, {
    method: payload ? "POST" : "GET",
    headers: payload ? { "Content-Type": "application/json" } : undefined,
    body: payload ? JSON.stringify(payload) : undefined,
  });

  const data = await response.json().catch(() => ({}));
  if (!response.ok) {
    throw new Error(data.error || t("label_unknown_request_error"));
  }
  return data;
}

async function streamRequest(url, payload, onEvent) {
  const response = await fetch(url, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  });

  if (!response.ok) {
    const data = await response.json().catch(() => ({}));
    throw new Error(data.error || t("label_unknown_request_error"));
  }
  if (!response.body) {
    throw new Error("Streaming is unavailable in this runtime.");
  }

  const reader = response.body.getReader();
  const decoder = new TextDecoder();
  let buffer = "";

  while (true) {
    const { done, value } = await reader.read();
    if (done) {
      break;
    }
    buffer += decoder.decode(value, { stream: true });
    const lines = buffer.split("\n");
    buffer = lines.pop() || "";
    for (const line of lines) {
      const trimmed = line.trim();
      if (!trimmed) {
        continue;
      }
      const event = JSON.parse(trimmed);
      if (event.error) {
        throw new Error(event.error);
      }
      onEvent(event);
    }
  }

  if (buffer.trim()) {
    const event = JSON.parse(buffer.trim());
    if (event.error) {
      throw new Error(event.error);
    }
    onEvent(event);
  }
}

function buildProgressText(baseMessage, event, fallbackDoneText) {
  const lines = [baseMessage];
  if (typeof event.percent === "number" && Number.isFinite(event.percent)) {
    lines.push(`${t("status_progress")}: ${event.percent.toFixed(1)}%`);
  }
  if (event.message) {
    lines.push(event.message);
  }
  if (event.done) {
    lines.push(fallbackDoneText);
  }
  if (event.outputPath) {
    lines.push(`${t("label_saved_to")}: ${event.outputPath}`);
  }
  if (event.duration) {
    lines.push(`${t("label_elapsed")}: ${event.duration}`);
  }
  if (event.command) {
    lines.push("");
    lines.push(`${t("label_command")}:`);
    lines.push(event.command);
  }
  return lines.join("\n");
}

async function runStreamedRender(url, payload, outputNode, baseMessage, fallbackDoneText, onDone) {
  activeRenderOutput = outputNode;
  setOutput(outputNode, baseMessage, false);
  let lastEvent = null;
  try {
    await streamRequest(url, payload, (event) => {
      lastEvent = event;
      setOutput(outputNode, buildProgressText(baseMessage, event, fallbackDoneText), false);
    });
    if (!lastEvent || !lastEvent.done) {
      throw new Error("Render stream finished unexpectedly.");
    }
    if (onDone) {
      onDone(lastEvent);
    }
  } catch (error) {
    if (lastEvent && lastEvent.done) {
      if (onDone) {
        onDone(lastEvent);
      }
      return;
    }
    throw error;
  } finally {
    activeRenderOutput = null;
  }
}

async function pickFile(kind) {
  const result = await request("/api/pick-file", { kind });
  return (result.path || "").trim();
}

async function pickDirectory() {
  const result = await request("/api/pick-directory", {});
  return (result.path || "").trim();
}

async function pickSavePath(kind, path) {
  const result = await request("/api/pick-save", { kind, path });
  return (result.path || "").trim();
}

async function pathExists(path) {
  const result = await request("/api/path-exists", { path });
  return !!result.exists;
}

function setOutput(node, text, isError = false) {
  node.textContent = text;
  node.classList.toggle("error", isError);
}

function fmtSeconds(seconds) {
  const ms = Math.round(seconds * 1000);
  return `${seconds.toFixed(3)} ${t("unit_seconds_short")} (${ms} ${t("unit_milliseconds_short")})`;
}

function currentSyncPayload() {
  return {
    videoPath: document.getElementById("videoPath").value.trim(),
    audioPath: document.getElementById("audioPath").value.trim(),
    analyzeSeconds: Number(document.getElementById("analyzeSeconds").value || 180),
    maxLagSeconds: Number(document.getElementById("maxLagSeconds").value || 12),
  };
}

function currentPreviewSeconds() {
  return Number(document.getElementById("previewMode").value || 0);
}

function resolveSyncRenderOutputPath() {
  const rawOutput = document.getElementById("outputPath").value.trim();
  const videoPath = document.getElementById("videoPath").value.trim().replace(/\//g, "\\");
  const videoBase = videoPath
    ? videoPath.replace(/.*\\/, "").replace(/\.[^.]+$/, "")
    : "camera";
  const defaultName = `${videoBase}_sync.mp4`;

  if (!rawOutput) {
    if (videoPath.includes("\\")) {
      return `${videoPath.replace(/\\[^\\]+$/, "")}\\${defaultName}`;
    }
    return defaultName;
  }

  const normalized = rawOutput.replace(/\//g, "\\");
  const looksLikeFile = /\.[^\\/.]+$/.test(normalized);
  if (looksLikeFile) {
    return normalized;
  }
  return `${normalized.replace(/\\+$/, "")}\\${defaultName}`;
}

function currentMulticamPreviewSeconds() {
  const mode = currentMulticamPreviewMode();
  if (mode === "cuts") {
    return 240;
  }
  return Number(mode || 0);
}

function currentMulticamPreviewMode() {
  return String(document.getElementById("multicamPreviewMode").value || "0");
}

function defaultMulticamTrackState() {
  return [1, 2, 3].map((slot) => ({
    slot,
    folderPath: "",
    sourceType: slot === 3 ? "auto" : "standard",
    leftSpeaker: slot === 3 ? "1" : "A",
    rightSpeaker: slot === 3 ? "2" : "B",
    manualSpeakerMapping: false,
    detailsOpen: false,
    files: [],
  }));
}

function getMulticamTrackState(slot) {
  return multicamTrackState.find((track) => Number(track.slot) === Number(slot));
}

function normalizeMulticamTrackState() {
  multicamTrackState = multicamTrackState.map((track, index) => {
    const slot = Number(track.slot || index + 1);
    return {
      slot,
      folderPath: String(track.folderPath || "").trim(),
      sourceType: String(track.sourceType || (slot === 3 ? "auto" : "standard")),
      leftSpeaker: String(track.leftSpeaker || (slot === 3 ? "1" : "A")),
      rightSpeaker: String(track.rightSpeaker || (slot === 3 ? "2" : "B")),
      manualSpeakerMapping: Boolean(track.manualSpeakerMapping),
      detailsOpen: Boolean(track.detailsOpen),
      files: Array.isArray(track.files) ? track.files.map((item) => String(item || "").trim()).filter(Boolean) : [],
    };
  }).filter((track) => track.slot >= 1 && track.slot <= 3);
}

function getMulticamTrackTitle(slot) {
  return t(`multicam_camera_${slot}`) || `${t("multicam_camera")} ${slot}`;
}

function formatMulticamTrackPartsCount(track) {
  const count = Array.isArray(track?.files) ? track.files.length : 0;
  return t("multicam_found_parts", { count });
}

function findMeasuredMulticamPart(slot, partIndex) {
  const cameras = lastMulticamResult?.cameras;
  if (!Array.isArray(cameras)) {
    return null;
  }
  return cameras.find((item) => Number(item.trackSlot) === Number(slot) && Number(item.partIndex) === Number(partIndex)) || null;
}

function findMeasuredMulticamPartByPath(slot, path) {
  const cameras = lastMulticamResult?.cameras;
  if (!Array.isArray(cameras)) {
    return null;
  }
  const normalizedPath = normalizeComparablePath(path);
  return cameras.find((item) =>
    Number(item.trackSlot) === Number(slot) &&
    normalizeComparablePath(item.path || "") === normalizedPath) || null;
}

function findMulticamDetectedMapping(slot) {
  const cameras = Array.isArray(lastMulticamResult?.cameras) ? lastMulticamResult.cameras : [];
  return cameras.find((item) => Number(item.trackSlot) === Number(slot) && (item.detectedLeftSpeaker || item.detectedRightSpeaker)) || null;
}

function formatCam3SideLabel(value) {
  const normalized = String(value || "").trim().toLowerCase();
  if (normalized === "1" || normalized === "cam1" || normalized === "camera1") {
    return `${t("multicam_camera")} 1`;
  }
  if (normalized === "2" || normalized === "cam2" || normalized === "camera2") {
    return `${t("multicam_camera")} 2`;
  }
  if (normalized === "a" || normalized === "b") {
    return t(`multicam_speaker_${normalized}`);
  }
  return String(value || "");
}

async function setMulticamTrackFolder(track, folderPath, options = {}) {
  const shouldRender = options.render !== false;
  track.folderPath = String(folderPath || "").trim();
  lastMulticamResult = null;
  if (Number(track.slot) === 3) {
    track.manualSpeakerMapping = false;
    track.leftSpeaker = "1";
    track.rightSpeaker = "2";
  }
  if (!track.folderPath) {
    track.files = [];
    if (shouldRender) {
      renderMulticamTrackCards();
    }
    return;
  }
  const result = await request("/api/list-folder-videos", { folderPath: track.folderPath });
  track.folderPath = String(result.folderPath || track.folderPath).trim();
  track.files = Array.isArray(result.paths) ? result.paths.map((item) => String(item || "").trim()).filter(Boolean) : [];
  if (shouldRender) {
    renderMulticamTrackCards();
  }
}

async function autofillMulticamProjectFromMasterAudio(masterAudioPath, options = {}) {
  const normalizedMasterPath = normalizeProjectPath(masterAudioPath);
  if (!normalizedMasterPath) {
    return;
  }

  const detection = await detectMulticamProjectRoot(normalizedMasterPath);
  if (!detection.found) {
    setOutput(multicamOutput, t("multicam_project_autofill_missing"), false);
    return;
  }

  const lines = [t("multicam_project_autofill_done", { root: detection.root })];
  for (const track of multicamTrackState) {
    const folder = await findCameraFolderInProject(detection.root, track.slot);
    if (folder) {
      await setMulticamTrackFolder(track, folder, { render: false });
      lines.push(t("multicam_project_autofill_camera", {
        camera: getMulticamTrackTitle(track.slot),
        folder: basename(folder),
        count: track.files.length,
      }));
    } else {
      track.folderPath = "";
      track.files = [];
      lines.push(t("multicam_project_autofill_camera_missing", {
        camera: getMulticamTrackTitle(track.slot),
      }));
    }
  }

  const outDir = await firstExistingProjectPath(
    MULTICAM_PROJECT_OUTPUT_FOLDERS.map((name) => pathJoin(detection.root, name)),
  );
  if (outDir) {
    const outputPath = await nextAvailableMulticamOutputPath(outDir);
    const outputNode = document.getElementById("multicamRenderOutput");
    const currentOutput = outputNode?.value?.trim() || "";
    const shouldSetOutput = options.overwriteOutput ||
      !currentOutput ||
      normalizeComparablePath(currentOutput) === normalizeComparablePath(lastAutofilledMulticamOutputPath);
    if (outputNode && shouldSetOutput) {
      outputNode.value = outputPath;
      lastAutofilledMulticamOutputPath = outputPath;
    }
    lines.push(t("multicam_project_autofill_output", { path: outputPath }));
  }

  renderMulticamTrackCards();
  setOutput(multicamOutput, lines.join("\n"), false);
}

function moveMulticamTrackFile(track, fromIndex, toIndex) {
  const files = Array.isArray(track.files) ? [...track.files] : [];
  if (fromIndex < 0 || fromIndex >= files.length || toIndex < 0 || toIndex >= files.length || fromIndex === toIndex) {
    return;
  }
  const [moved] = files.splice(fromIndex, 1);
  files.splice(toIndex, 0, moved);
  track.files = files;
  lastMulticamResult = null;
  renderMulticamTrackCards();
}

function createMulticamFileList(track) {
  const list = createNode("div", { className: "multicam-file-list" });
  if (!track.files.length) {
    list.appendChild(createNode("div", { className: "multicam-file-item empty", text: t("multicam_no_parts_found") }));
    return list;
  }
  track.files.forEach((path, index) => {
    const measured = findMeasuredMulticamPartByPath(track.slot, path) || findMeasuredMulticamPart(track.slot, index + 1);
    const line = createNode("div", { className: "multicam-file-item" });
    const bits = [basename(path)];
    if (measured) {
      bits.push(`${t("label_delay")}: ${fmtSeconds(measured.delaySeconds)}`);
      bits.push(`${t("label_confidence")}: ${measured.confidence}`);
    }
    const text = createNode("span", { className: "multicam-file-item-text", text: bits.join("  ·  ") });
    const actions = createNode("div", { className: "multicam-file-item-actions" });
    const moveLeft = createNode("button", { className: "mini-btn icon-only", text: "←" });
    moveLeft.type = "button";
    moveLeft.disabled = index === 0;
    moveLeft.title = "Move left";
    moveLeft.addEventListener("click", (event) => {
      event.preventDefault();
      event.stopPropagation();
      moveMulticamTrackFile(track, index, index - 1);
    });
    const moveRight = createNode("button", { className: "mini-btn icon-only", text: "→" });
    moveRight.type = "button";
    moveRight.disabled = index === track.files.length - 1;
    moveRight.title = "Move right";
    moveRight.addEventListener("click", (event) => {
      event.preventDefault();
      event.stopPropagation();
      moveMulticamTrackFile(track, index, index + 1);
    });
    actions.append(moveLeft, moveRight);
    line.append(text, actions);
    list.appendChild(line);
  });
  return list;
}

function createCam3Details(track) {
  const panel = createNode("div", { className: "multicam-track-details multicam-track-details-static" });
  const body = createNode("div", { className: "multicam-details-body" });
  body.appendChild(createNode("div", { className: "multicam-track-status", text: t("multicam_auto_mode") }));
  const mapping = findMulticamDetectedMapping(track.slot);
  let mappingText = t("multicam_auto_mapping_pending");
  if (track.manualSpeakerMapping) {
    mappingText = t("multicam_auto_mapping_detected", {
      left: formatCam3SideLabel(track.leftSpeaker),
      right: formatCam3SideLabel(track.rightSpeaker),
      confidence: "100%",
    });
  } else if (mapping) {
    const confidence = Number(mapping.mappingConfidence || 0);
    if (mapping.detectedLeftSpeaker && mapping.detectedRightSpeaker) {
      mappingText = t("multicam_auto_mapping_detected", {
        left: formatCam3SideLabel(mapping.detectedLeftSpeaker),
        right: formatCam3SideLabel(mapping.detectedRightSpeaker),
        confidence: `${Math.round(confidence * 100)}%`,
      });
    } else {
      mappingText = t("multicam_auto_mapping_low");
    }
  }
  body.appendChild(createNode("div", { className: "multicam-track-status", text: mappingText }));
  const swapBtn = createNode("button", { className: "mini-btn", text: t("multicam_swap_sides") });
  swapBtn.type = "button";
  swapBtn.addEventListener("mousedown", (event) => {
    event.preventDefault();
    event.stopPropagation();
    event.stopImmediatePropagation();
  });
  swapBtn.addEventListener("click", (event) => {
    event.preventDefault();
    event.stopPropagation();
    event.stopImmediatePropagation();
    const effectiveLeft = track.manualSpeakerMapping
      ? String(track.leftSpeaker || "1")
      : String(mapping?.detectedLeftSpeaker || track.leftSpeaker || "1");
    const nextLeft = effectiveLeft === "1" ? "2" : "1";
    track.leftSpeaker = nextLeft;
    track.rightSpeaker = nextLeft === "1" ? "2" : "1";
    track.manualSpeakerMapping = true;
    renderMulticamTrackCards();
  });
  body.appendChild(swapBtn);
  panel.appendChild(body);
  return panel;
}

function createMulticamTrackCard(track) {
  const card = createNode("div", { className: "multicam-track-card" });
  const head = createNode("div", { className: "multicam-track-head" });
  head.append(
    createNode("div", { className: "multicam-track-title", text: getMulticamTrackTitle(track.slot) }),
    createNode("div", { className: "multicam-track-meta", text: formatMulticamTrackPartsCount(track) }),
  );
  card.appendChild(head);

  const folderGroup = createNode("div", { className: "input-group droppable multicam-folder-row" });
  const folderPrefix = createNode("span", { className: "input-prefix", text: t("multicam_folder") });
  const folderInput = createNode("input", {
    type: "text",
    value: track.folderPath || "",
    placeholder: "C:\\Video\\Cam1",
  });
  folderInput.addEventListener("input", (event) => {
    track.folderPath = event.target.value;
  });
  folderInput.addEventListener("change", async (event) => {
    try {
      await setMulticamTrackFolder(track, event.target.value);
    } catch (error) {
      setOutput(multicamOutput, error.message, true);
    }
  });
  const browseBtn = createNode("button", { className: "browse-btn", text: t("browse_btn") });
  browseBtn.type = "button";
  browseBtn.addEventListener("click", async () => {
    try {
      const path = await pickDirectory();
      if (path) {
        await setMulticamTrackFolder(track, path);
      }
    } catch (error) {
      setOutput(multicamOutput, error.message, true);
    }
  });
  folderGroup.append(folderPrefix, folderInput, browseBtn);
  wireDropTarget(folderInput, { multiple: false });
  card.appendChild(folderGroup);

  if (!track.files.length) {
    card.appendChild(createNode("div", { className: "multicam-track-status", text: t("multicam_folder_empty") }));
  }

  card.appendChild(createMulticamFileList(track));

  if (track.slot === 3 && track.files.length) {
    card.appendChild(createCam3Details(track));
  }

  return card;
}

function renderMulticamTrackCards() {
  normalizeMulticamTrackState();
  const host = document.getElementById("multicamTracksHost");
  if (!host) {
    return;
  }
  host.replaceChildren(...multicamTrackState.map((track) => createMulticamTrackCard(track)));
}

function currentMulticamTracks() {
  normalizeMulticamTrackState();
  return multicamTrackState
    .map((track) => ({
      slot: track.slot,
      folderPath: track.folderPath,
      sourceType: track.sourceType,
      leftSpeaker: track.leftSpeaker,
      rightSpeaker: track.rightSpeaker,
      manualSpeakerMapping: track.manualSpeakerMapping,
      files: track.files.map((path) => String(path || "").trim()).filter(Boolean),
      paths: track.files.map((path) => String(path || "").trim()).filter(Boolean),
    }))
    .filter((track) => track.files.length > 0);
}

function deriveMulticamAlignedDir() {
  const renderOutput = document.getElementById("multicamRenderOutput").value.trim();
  if (renderOutput) {
    const normalized = renderOutput.replace(/\//g, "\\");
    const looksLikeFile = /\.[^\\/.]+$/.test(normalized);
    const baseDir = looksLikeFile
      ? normalized.replace(/\\[^\\]+$/, "")
      : normalized.replace(/\\+$/, "");
    if (baseDir) {
      return `${baseDir}\\aligned`;
    }
  }
  const masterAudioPath = document.getElementById("masterAudioPath").value.trim().replace(/\//g, "\\");
  if (masterAudioPath.includes("\\")) {
    return masterAudioPath.replace(/\\[^\\]+$/, "\\aligned");
  }
  return "";
}

async function resolveMulticamRenderOutputPath() {
  const rawOutput = document.getElementById("multicamRenderOutput").value.trim();
  const masterAudioPath = document.getElementById("masterAudioPath").value.trim().replace(/\//g, "\\");
  const defaultName = defaultMulticamOutputName();

  if (!rawOutput) {
    if (masterAudioPath.includes("\\")) {
      return nextAvailableMulticamOutputPath(masterAudioPath.replace(/\\[^\\]+$/, ""));
    }
    return defaultName;
  }

  const normalized = rawOutput.replace(/\//g, "\\");
  const looksLikeFile = /\.[^\\/.]+$/.test(normalized);
  if (looksLikeFile) {
    if (normalizeComparablePath(normalized) === normalizeComparablePath(lastAutofilledMulticamOutputPath)) {
      const parentDir = pathDirectory(normalized);
      if (parentDir) {
        return nextAvailableMulticamOutputPath(parentDir);
      }
    }
    return normalized;
  }
  return nextAvailableMulticamOutputPath(normalized.replace(/\\+$/, ""));
}

function currentMulticamPayload() {
  const cameraTracks = currentMulticamTracks();
  return {
    masterAudioPath: document.getElementById("masterAudioPath").value.trim(),
    cameraTracks,
    cameraPaths: cameraTracks.flatMap((track) => track.files || track.paths || []),
    analyzeSeconds: 180,
    maxLagSeconds: 900,
  };
}

function currentMicMixPaths() {
  return String(document.getElementById("micAudioPaths")?.value || "")
    .split(/\r?\n/)
    .map((item) => item.trim())
    .filter(Boolean);
}

function updateMasterAudioModeUI() {
  const mode = document.getElementById("masterAudioMode")?.value || "external";
  const panel = document.getElementById("micMixPanel");
  if (panel) {
    panel.hidden = mode !== "micmix";
  }
}

function formatMicMixResult(result) {
  const micLines = (Array.isArray(result.mics) ? result.mics : []).map((mic) => {
    const bits = [
      `${mic.label || `Mic ${mic.index}`}: ${mic.path}`,
      `  ${t("label_delay")}: ${fmtSeconds(Number(mic.delaySeconds || 0))}`,
      `  ${t("label_confidence")}: ${mic.confidence}`,
      `  ${t("label_duration")}: ${mic.duration} ${t("unit_seconds_short")}`,
      `  offset in mix: ${fmtSeconds(Number(mic.offsetSeconds || 0))}`,
    ];
    if (mic.reference) {
      bits.push(`  ${t("label_reference_mic")}`);
    }
    if (mic.warning) {
      bits.push(`  ${t("label_note")}: ${mic.warning}`);
    }
    return bits.join("\n");
  });
  const warnings = Array.isArray(result.warnings) ? result.warnings : [];
  return [
    t("label_mic_mix_complete"),
    `${t("label_saved_to")}: ${result.outputPath}`,
    result.planPath ? `${t("label_mic_mix_plan")}: ${result.planPath}` : "",
    `${t("label_timeline_duration")}: ${result.duration} ${t("unit_seconds_short")}`,
    `${t("label_reference_mic")}: ${result.referencePath}`,
    `${t("label_mix_mode")}: ${result.mixMode}`,
    warnings.length > 0 ? `Warnings:\n${warnings.join("\n")}` : "",
    "",
    ...micLines,
    "",
    `${t("label_command")}:`,
    result.command || "",
  ].filter(Boolean).join("\n");
}

async function prepareMicMix() {
  const audioPaths = currentMicMixPaths();
  setOutput(multicamOutput, t("status_mic_mix_preparing"), false);
  const result = await request("/api/prepare-mic-mix", {
    audioPaths,
    analyzeSeconds: 300,
    maxLagSeconds: 900,
  });
  if (result.status === "failed" || result.error) {
    throw new Error([
      result.error || t("label_unknown_request_error"),
      result.planPath ? `${t("label_mic_mix_plan")}: ${result.planPath}` : "",
    ].filter(Boolean).join("\n"));
  }
  const masterAudioNode = document.getElementById("masterAudioPath");
  if (masterAudioNode) {
    masterAudioNode.value = result.outputPath || "";
  }
  lastMulticamResult = null;
  await autofillMulticamProjectFromMasterAudio(result.outputPath, { overwriteOutput: true });
  setOutput(multicamOutput, formatMicMixResult(result), false);
}

function multicamAnalysisSignature(payload) {
  return JSON.stringify({
    masterAudioPath: normalizeComparablePath(payload.masterAudioPath),
    cameraTracks: (payload.cameraTracks || []).map((track) => ({
      slot: Number(track.slot || 0),
      folderPath: normalizeComparablePath(track.folderPath || ""),
      sourceType: String(track.sourceType || "standard"),
      leftSpeaker: String(track.leftSpeaker || "A"),
      rightSpeaker: String(track.rightSpeaker || "B"),
      manualSpeakerMapping: Boolean(track.manualSpeakerMapping),
      paths: ((track.files || track.paths) || []).map((item) => normalizeComparablePath(item)),
    })),
    analyzeSeconds: Number(payload.analyzeSeconds || 0),
    maxLagSeconds: Number(payload.maxLagSeconds || 0),
  });
}

function formatMulticamPartLabel(item) {
  const slot = Number(item?.trackSlot || item?.trackIndex + 1 || 0) || 1;
  const part = Number(item?.partIndex || 0) || 1;
  return `${t("multicam_camera")} ${slot} / ${t("multicam_part")} ${part}`;
}

function describeMulticamRole(role) {
  switch (String(role || "").trim().toLowerCase()) {
    case "left-close":
      return t("multicam_role_left");
    case "right-close":
      return t("multicam_role_right");
    case "wide":
      return t("multicam_role_wide");
    default:
      return t("multicam_role_standard");
  }
}

function describeMulticamSelectionReason(reason) {
  switch (String(reason || "").trim().toLowerCase()) {
    case "cam3-insert":
      return currentLanguage === "ru" ? "вставка Cam 3" : "Cam 3 insert";
    case "cam3-fallback-base-unavailable":
      return currentLanguage === "ru" ? "Cam 3 закрывает перестоп базовой камеры" : "Cam 3 fallback while base camera is unavailable";
    case "other-base-fallback":
      return currentLanguage === "ru" ? "фоллбек на вторую базовую камеру" : "fallback to the other base camera";
    default:
      return currentLanguage === "ru" ? "базовая камера" : "base camera";
  }
}

function basename(path) {
  return String(path || "").replace(/^.*[\\/]/, "");
}

function formatMulticamRenderSegments(segments, limit = 20) {
  const safeSegments = Array.isArray(segments) ? segments : [];
  const lines = safeSegments.slice(0, limit).map((segment) => {
    const extraBits = [];
    if (segment.baseTrackSlot) {
      extraBits.push(`${currentLanguage === "ru" ? "база" : "base"} Cam ${segment.baseTrackSlot}`);
    }
    if (segment.selectionReason) {
      extraBits.push(describeMulticamSelectionReason(segment.selectionReason));
    }
    const suffix = extraBits.length ? ` | ${extraBits.join(" | ")}` : "";
    return `${formatMulticamPartLabel(segment)} / ${describeMulticamRole(segment.role)} / ${basename(segment.path)}: ${fmtSeconds(segment.timelineStart)} -> ${fmtSeconds(segment.timelineEnd)} | src ${fmtSeconds(segment.sourceStart)} -> ${fmtSeconds(segment.sourceEnd)}${suffix}`;
  });
  if (safeSegments.length > limit) {
    lines.push(t("label_more_segments", { count: safeSegments.length - limit }));
  }
  return lines;
}

function reusableMulticamMeasuredCameras(payload) {
  if (!lastMulticamResult || !Array.isArray(lastMulticamResult.cameras)) {
    return [];
  }
  if (lastMulticamResult.analysisSignature !== multicamAnalysisSignature(payload)) {
    return [];
  }
  return lastMulticamResult.cameras;
}

function currentAISettings() {
  return {
    editMode: "ai",
    assemblyAiKey: document.getElementById("assemblyAiKey").value.trim(),
  };
}

function validateMulticamRenderPayload(payload) {
  void payload;
  return;
  /*
	if (!payload.assemblyAiKey) {
    throw new Error("Для Smart AI в Multicam укажите ключ AssemblyAI.");
  }
  */
}

function createNode(tag, options = {}) {
  const node = document.createElement(tag);
  if (options.id) {
    node.id = options.id;
  }
  if (options.className) {
    node.className = options.className;
  }
  if (options.text) {
    node.textContent = options.text;
  }
  if (options.type) {
    node.type = options.type;
  }
  if (options.value !== undefined) {
    node.value = options.value;
  }
  if (options.placeholder) {
    node.placeholder = options.placeholder;
  }
  if (options.dataset) {
    Object.entries(options.dataset).forEach(([key, value]) => {
      node.dataset[key] = value;
    });
  }
  return node;
}

function decodeDroppedURI(value) {
  if (!value) {
    return "";
  }
  if (value.startsWith("file://")) {
    try {
      return decodeURIComponent(new URL(value).pathname);
    } catch (_) {
      return value;
    }
  }
  return value;
}

function collectDroppedPaths(event) {
  const files = Array.from(event.dataTransfer?.files || []);
  const filePaths = files
    .map((file) => file.path || file.name || "")
    .filter(Boolean);
  if (filePaths.length > 0) {
    return filePaths;
  }

  const uriList = (event.dataTransfer?.getData("text/uri-list") || "")
    .split("\n")
    .map((item) => item.trim())
    .filter(Boolean)
    .map(decodeDroppedURI);
  if (uriList.length > 0) {
    return uriList;
  }

  const plainText = event.dataTransfer?.getData("text/plain") || "";
  return plainText
    .split("\n")
    .map((item) => decodeDroppedURI(item.trim()))
    .filter(Boolean);
}

function wireDropTarget(element, { multiple = false } = {}) {
  const targetField = element.matches("input, textarea, select")
    ? element
    : element.querySelector("input, textarea, select");
  if (!targetField) {
    return;
  }
  const enter = (event) => {
    event.preventDefault();
    element.classList.add("drop-active");
  };
  const leave = (event) => {
    event.preventDefault();
    element.classList.remove("drop-active");
  };
  const over = (event) => {
    event.preventDefault();
  };
  const drop = (event) => {
    event.preventDefault();
    element.classList.remove("drop-active");
    const paths = collectDroppedPaths(event);
    if (paths.length === 0) {
      return;
    }
    targetField.value = multiple ? paths.join("\n") : paths[0];
    targetField.dispatchEvent(new Event("input", { bubbles: true }));
    targetField.dispatchEvent(new Event("change", { bubbles: true }));
  };

  element.addEventListener("dragenter", enter);
  element.addEventListener("dragleave", leave);
  element.addEventListener("dragover", over);
  element.addEventListener("drop", drop);
}

async function loadSystem(writeOutput = true) {
  try {
    const info = await request("/api/system");
    const displayName = `${info.name} ${info.version}`;
    currentSystemDisplayName = displayName;
    updateTitleFromState();
    const chips = [
      displayName,
      `${t("system_http")}: ${info.address}`,
      `ffmpeg: ${info.ffmpegPath || t("system_ffmpeg_missing")}`,
      `ffprobe: ${info.ffprobePath || t("system_ffprobe_missing")}`,
    ];
    if (info.remoteTools?.installedVersion) {
      chips.push(`ffmpeg-over-ip: ${info.remoteTools.installedVersion}`);
    }
    if (Array.isArray(info.bundledComponents) && info.bundledComponents.length > 0) {
      chips.push(...info.bundledComponents.map((item) => `${item.name}: ${item.version}`));
    }
    const systemInfoNode = document.getElementById("systemInfo");
    if (systemInfoNode) {
      systemInfoNode.replaceChildren(...chips.map((item) => {
        const chip = document.createElement("div");
        chip.className = "chip";
        chip.textContent = item;
        return chip;
      }));
    }
    if (writeOutput) {
      setOutput(
        backendOutput,
        [
          displayName,
          `${t("system_http")}: ${info.address}`,
          `ffmpeg: ${info.ffmpegPath || t("system_ffmpeg_missing")}`,
          `ffprobe: ${info.ffprobePath || t("system_ffprobe_missing")}`,
          info.remoteTools?.installedVersion ? `ffmpeg-over-ip: ${info.remoteTools.installedVersion}` : "",
          "",
          ...((info.bundledComponents || []).map((item) => `${item.name}: ${item.version}`)),
        ].filter(Boolean).join("\n"),
        false,
      );
    }
  } catch (error) {
    currentSystemDisplayName = "";
    updateTitleFromState();
    const systemInfoNode = document.getElementById("systemInfo");
    if (systemInfoNode) {
      const chip = document.createElement("div");
      chip.className = "chip";
      chip.textContent = `${t("system_unavailable")}: ${error.message}`;
      systemInfoNode.replaceChildren(chip);
    }
    if (writeOutput) {
      setOutput(backendOutput, `${t("system_unavailable")}: ${error.message}`, true);
    }
  }
}

document.getElementById("analyzeMulticamBtn").addEventListener("click", async () => {
  setOutput(multicamOutput, t("status_multicam_analyzing"), false);
  try {
    const payload = currentMulticamPayload();
    const result = await request("/api/analyze-multicam", payload);
    const exportResult = await request("/api/export-multicam-plan", {
      ...payload,
      measuredCameras: result.cameras,
      outputDir: deriveMulticamAlignedDir(),
      crf: Number(document.getElementById("multicamCrf").value || 18),
      preset: document.getElementById("multicamPreset").value,
      ...currentBackendPayload(),
    });
    lastMulticamResult = {
      ...result,
      exportPlan: exportResult,
      analysisSignature: multicamAnalysisSignature(payload),
    };
    renderMulticamTrackCards();

    const coverageLabel = currentLanguage === "ru" ? "Покрытие" : "Coverage";
    const analysisLines = result.cameras.map((camera) => {
      const mappingText = String(camera.sourceType || "") === "horizontal-dual"
        ? (camera.detectedLeftSpeaker && camera.detectedRightSpeaker
          ? t("multicam_auto_mapping_detected", {
            left: formatCam3SideLabel(camera.detectedLeftSpeaker),
            right: formatCam3SideLabel(camera.detectedRightSpeaker),
            confidence: `${Math.round(Number(camera.mappingConfidence || 0) * 100)}%`,
          })
          : t("multicam_auto_mapping_low"))
        : "";
      const extraNote = String(camera.sourceType || "") === "horizontal-dual"
        ? `\n  ${t("label_note")}: ${camera.recommendation}\n  ${t("multicam_mapping_label")}: ${mappingText}\n  ${t("multicam_virtual_roles_note")}`
        : `\n  ${t("label_note")}: ${camera.recommendation}`;
      return [
        `${formatMulticamPartLabel(camera)}: ${camera.path}`,
        `  ${t("label_delay")}: ${fmtSeconds(camera.delaySeconds)}`,
        `  ${t("label_confidence")}: ${camera.confidence}`,
        `  ${t("label_duration")}: ${camera.duration} ${t("unit_seconds_short")}`,
        `  ${coverageLabel}: ${fmtSeconds(camera.coverageStart)} -> ${fmtSeconds(camera.coverageEnd)}`,
        extraNote.trimEnd(),
      ].join("\n");
    });

    const exportLines = exportResult.plans.map((plan) => {
      return [
        `${formatMulticamPartLabel(plan)}: ${plan.path}`,
        `${t("label_delay")}: ${fmtSeconds(plan.delaySeconds)}`,
        `${t("label_confidence")}: ${plan.confidence}`,
        `${t("label_output")}: ${plan.outputPath}`,
        `${t("label_strategy")}: ${plan.strategy}`,
        `${t("label_command")}:`,
        plan.command,
      ].join("\n");
    });

    setOutput(multicamOutput, [...analysisLines, exportResult.note, "", ...exportLines].join("\n\n"), false);
  } catch (error) {
    setOutput(multicamOutput, error.message, true);
  }
});

document.getElementById("renderMulticamBtn").addEventListener("click", async () => {
  const requestedOutputPath = document.getElementById("multicamRenderOutput").value.trim();
  const resolvedOutputPath = await resolveMulticamRenderOutputPath();
  const outputNode = document.getElementById("multicamRenderOutput");
  if (outputNode && resolvedOutputPath && normalizeComparablePath(resolvedOutputPath) !== normalizeComparablePath(requestedOutputPath)) {
    outputNode.value = resolvedOutputPath;
    lastAutofilledMulticamOutputPath = resolvedOutputPath;
  }
  const previewSeconds = currentMulticamPreviewSeconds();
  let measuredCameras = [];
  try {
    const basePayload = currentMulticamPayload();
    const payload = {
      ...basePayload,
      measuredCameras: reusableMulticamMeasuredCameras(basePayload),
      outputPath: resolvedOutputPath,
      previewSeconds,
      previewMode: currentMulticamPreviewMode(),
      crf: Number(document.getElementById("multicamCrf").value || 18),
      preset: document.getElementById("multicamPreset").value,
      shotWindowSeconds: 1,
      minShotSeconds: 2.5,
      primaryCamera: 1,
      ...currentAISettings(),
      ...currentBackendPayload(),
    };
    validateMulticamRenderPayload(payload);
    if (!confirmPreviewRender(previewSeconds, "multicam")) {
      return;
    }
    measuredCameras = payload.measuredCameras;
    await runStreamedRender("/api/render-multicam-stream", payload, multicamOutput, t("status_multicam_rendering"), t("label_multicam_render_complete"), (result) => {
      lastMulticamResult = { ...(lastMulticamResult || {}), ...result };
      renderMulticamTrackCards();
      const totalTimelineSeconds = typeof result.totalSeconds === "number"
        ? result.totalSeconds
        : result.totalTime;

      const shots = Array.isArray(result.shots) ? result.shots : [];
      const renderSegments = Array.isArray(result.renderSegments) ? result.renderSegments : [];
      const shotLines = shots.slice(0, 12).map((shot) => {
        return `${t("label_camera")} ${shot.cameraIndex}: ${fmtSeconds(shot.start)} -> ${fmtSeconds(shot.end)}`;
      });
      const moreShots = shots.length > 12
        ? [t("label_more_segments", { count: shots.length - 12 })]
        : [];
      const renderSegmentLines = formatMulticamRenderSegments(renderSegments, 20);
      const timingWarnings = Array.isArray(result.timingWarnings) ? result.timingWarnings : [];
      const assemblyCacheLine = result.assemblyAiCachePath
        ? `AssemblyAI cache: ${result.assemblyAiCacheUsed ? "reused" : "saved"} | ${result.assemblyAiCachePath}`
        : "";
      const reuseSummary = typeof result.reusedParts === "number" || typeof result.recalculatedParts === "number"
        ? `${t("label_reuse_summary")}: ${Number(result.reusedParts || 0)} ${t("label_reused")}, ${Number(result.recalculatedParts || 0)} ${t("label_recalculated")}`
        : "";

      setOutput(
        multicamOutput,
        [
          t("label_multicam_render_complete"),
          `${measuredCameras.length > 0 ? t("label_offsets_source_cached") : t("label_offsets_source_fresh")}`,
          reuseSummary,
          previewSeconds > 0 ? `${t("label_preview_render")}: ${previewLabel(previewSeconds, currentMulticamPreviewMode())}` : "",
          `${t("label_saved_to")}: ${result.outputPath}`,
          `${t("label_elapsed")}: ${result.duration}`,
          `${t("label_timeline_duration")}: ${totalTimelineSeconds} ${t("unit_seconds_short")}`,
          typeof result.previewWindowStart === "number" && typeof result.previewWindowEnd === "number"
            ? `Preview master window: ${fmtSeconds(result.previewWindowStart)} -> ${fmtSeconds(result.previewWindowEnd)}${typeof result.previewBoundary === "number" && result.previewBoundary > 0 ? ` | boundary ${fmtSeconds(result.previewBoundary)}` : ""}`
            : "",
          typeof result.audioTrimStart === "number" && typeof result.audioTrimEnd === "number"
            ? `Audio master window: ${fmtSeconds(result.audioTrimStart)} -> ${fmtSeconds(result.audioTrimEnd)}`
            : "",
          assemblyCacheLine,
          `${t("label_shots")}: ${shots.length}`,
          result.planPath ? `plan: ${result.planPath}` : "",
          timingWarnings.length > 0 ? `Timing warnings:\n${timingWarnings.join("\n")}` : "",
          "",
          `${t("label_command")}:`,
          result.command,
          "",
          `${t("label_render_segments")}:`,
          ...renderSegmentLines,
          "",
          `${t("label_shot_plan_preview")}:`,
          ...shotLines,
          ...moreShots,
        ].filter(Boolean).join("\n"),
        false,
      );
    });
  } catch (error) {
    if (/network error/i.test(String(error.message || "")) && resolvedOutputPath) {
      try {
        if (await pathExists(resolvedOutputPath)) {
          const existingOutput = multicamOutput.textContent || "";
          setOutput(
            multicamOutput,
            [
              existingOutput,
              t("label_multicam_render_complete"),
              `${measuredCameras.length > 0 ? t("label_offsets_source_cached") : t("label_offsets_source_fresh")}`,
              previewSeconds > 0 ? `${t("label_preview_render")}: ${previewLabel(previewSeconds, currentMulticamPreviewMode())}` : "",
              `${t("label_saved_to")}: ${resolvedOutputPath}`,
              currentLanguage === "ru"
                ? "Поток оборвался уже после записи файла."
                : "Stream connection dropped after the file was written.",
            ].filter(Boolean).join("\n"),
            false,
          );
          return;
        }
      } catch (_) {
      }
    }
    setOutput(multicamOutput, error.message, true);
  }
});

async function cancelCurrentRender() {
  if (!activeRenderOutput) {
    return;
  }
  try {
    await request("/api/cancel", {});
    setOutput(activeRenderOutput, t("status_render_cancelled"), false);
  } catch (error) {
    setOutput(activeRenderOutput, error.message, true);
  }
}

document.getElementById("cancelMulticamBtn").addEventListener("click", cancelCurrentRender);

document.getElementById("masterAudioMode")?.addEventListener("change", updateMasterAudioModeUI);

document.getElementById("pickMicAudioBtn")?.addEventListener("click", async () => {
  try {
    const picked = await pickFile("mic-audio-multi");
    if (!picked) {
      return;
    }
    const existing = currentMicMixPaths();
    const next = uniqueProjectPaths([...existing, ...picked.split(/\r?\n/).map((item) => item.trim()).filter(Boolean)]);
    document.getElementById("micAudioPaths").value = next.join("\n");
  } catch (error) {
    setOutput(multicamOutput, error.message, true);
  }
});

document.getElementById("prepareMicMixBtn")?.addEventListener("click", async () => {
  try {
    await prepareMicMix();
  } catch (error) {
    setOutput(multicamOutput, error.message, true);
  }
});

document.getElementById("pickMasterAudioBtn").addEventListener("click", async () => {
  try {
    const path = await pickFile("master-audio");
    if (path) {
      const masterAudioNode = document.getElementById("masterAudioPath");
      masterAudioNode.value = path;
      await autofillMulticamProjectFromMasterAudio(path, { overwriteOutput: true });
    }
  } catch (error) {
    setOutput(multicamOutput, error.message, true);
  }
});

document.getElementById("masterAudioPath").addEventListener("change", async (event) => {
  try {
    await autofillMulticamProjectFromMasterAudio(event.target.value, { overwriteOutput: true });
  } catch (error) {
    setOutput(multicamOutput, error.message, true);
  }
});

multicamTrackState = defaultMulticamTrackState();
renderMulticamTrackCards();

// UI boot is loaded from /main.boot.js.
