---
title: API reference
description: Generated from the MyGo methods available to scripts.
---

Use the first column with Python (`mygo.`), Ruby (`MyGo.`) or Perl (import by name). Use the second with JavaScript and TypeScript (`mygo.`) or PHP (`MyGo::`). See [language examples](/languages) for imports. Window and Page methods take a numeric window ID first. The final function parameter of event methods is a callback. See [Values and events](/events). Clipboard and Shell calls require explicit permission. Other MyGo methods are available by default. See [Permissions](/permissions).


## App

| Python / Ruby / Perl | JS / TS / PHP | Go method | Go signature |
|---|---|---|---|
| `app_activation_policy` | `appActivationPolicy` | `App.ActivationPolicy` | `func() mygo.ActivationPolicy` |
| `app_add_recent_document` | `appAddRecentDocument` | `App.AddRecentDocument` | `func(string) error` |
| `app_chosen_locale` | `appChosenLocale` | `App.ChosenLocale` | `func() string` |
| `app_clear_browsing_data` | `appClearBrowsingData` | `App.ClearBrowsingData` | `func() error` |
| `app_clear_recent_documents` | `appClearRecentDocuments` | `App.ClearRecentDocuments` | `func() error` |
| `app_clear_window_states` | `appClearWindowStates` | `App.ClearWindowStates` | `func() error` |
| `app_focus` | `appFocus` | `App.Focus` | `func()` |
| `app_hide` | `appHide` | `App.Hide` | `func()` |
| `app_is_active` | `appIsActive` | `App.IsActive` | `func() bool` |
| `app_is_hidden` | `appIsHidden` | `App.IsHidden` | `func() bool` |
| `app_is_packaged` | `appIsPackaged` | `App.IsPackaged` | `func() bool` |
| `app_is_ready` | `appIsReady` | `App.IsReady` | `func() bool` |
| `app_is_url_scheme_registered` | `appIsUrlSchemeRegistered` | `App.IsURLSchemeRegistered` | `func(string) bool` |
| `app_languages` | `appLanguages` | `App.Languages` | `func() []string` |
| `app_locale` | `appLocale` | `App.Locale` | `func() string` |
| `app_name` | `appName` | `App.Name` | `func() string` |
| `app_on_did_become_active` | `appOnDidBecomeActive` | `App.OnDidBecomeActive` | `func(func()) func()` |
| `app_on_did_resign_active` | `appOnDidResignActive` | `App.OnDidResignActive` | `func(func()) func()` |
| `app_on_memory_warning` | `appOnMemoryWarning` | `App.OnMemoryWarning` | `func(func()) func()` |
| `app_on_quit_canceled` | `appOnQuitCanceled` | `App.OnQuitCanceled` | `func(func()) func()` |
| `app_on_window_all_closed` | `appOnWindowAllClosed` | `App.OnWindowAllClosed` | `func(func()) func()` |
| `app_open_at_login` | `appOpenAtLogin` | `App.OpenAtLogin` | `func() bool` |
| `app_path` | `appPath` | `App.Path` | `func(mygo.PathName) (string, error)` |
| `app_preferred_languages` | `appPreferredLanguages` | `App.PreferredLanguages` | `func() []string` |
| `app_quit` | `appQuit` | `App.Quit` | `func()` |
| `app_recent_documents` | `appRecentDocuments` | `App.RecentDocuments` | `func() []string` |
| `app_region` | `appRegion` | `App.Region` | `func() i18n.Region` |
| `app_register_url_scheme` | `appRegisterUrlScheme` | `App.RegisterURLScheme` | `func(string) error` |
| `app_restored_state` | `appRestoredState` | `App.RestoredState` | `func() []uint8` |
| `app_set_activation_policy` | `appSetActivationPolicy` | `App.SetActivationPolicy` | `func(mygo.ActivationPolicy)` |
| `app_set_badge_count` | `appSetBadgeCount` | `App.SetBadgeCount` | `func(int)` |
| `app_set_locale` | `appSetLocale` | `App.SetLocale` | `func(string)` |
| `app_set_name` | `appSetName` | `App.SetName` | `func(string)` |
| `app_set_open_at_login` | `appSetOpenAtLogin` | `App.SetOpenAtLogin` | `func(bool) error` |
| `app_set_path` | `appSetPath` | `App.SetPath` | `func(mygo.PathName, string)` |
| `app_set_version` | `appSetVersion` | `App.SetVersion` | `func(string)` |
| `app_show` | `appShow` | `App.Show` | `func()` |
| `app_show_about_panel` | `appShowAboutPanel` | `App.ShowAboutPanel` | `func(mygo.AboutPanelOptions)` |
| `app_unregister_url_scheme` | `appUnregisterUrlScheme` | `App.UnregisterURLScheme` | `func(string) error` |
| `app_version` | `appVersion` | `App.Version` | `func() string` |
| `app_was_opened_at_login` | `appWasOpenedAtLogin` | `App.WasOpenedAtLogin` | `func() bool` |

## Args

| Python / Ruby / Perl | JS / TS / PHP | Go method | Go signature |
|---|---|---|---|
| `args` | `args` | `Args` | `func() []string` |

## Clipboard

| Python / Ruby / Perl | JS / TS / PHP | Go method | Go signature |
|---|---|---|---|
| `clipboard_available_formats` | `clipboardAvailableFormats` | `Clipboard.AvailableFormats` | `func() []string` |
| `clipboard_clear` | `clipboardClear` | `Clipboard.Clear` | `func()` |
| `clipboard_flush` | `clipboardFlush` | `Clipboard.Flush` | `func() error` |
| `clipboard_formats` | `clipboardFormats` | `Clipboard.Formats` | `func() []transfer.Format` |
| `clipboard_on_changed` | `clipboardOnChanged` | `Clipboard.OnChanged` | `func(func()) func()` |
| `clipboard_read_files` | `clipboardReadFiles` | `Clipboard.ReadFiles` | `func() ([]string, error)` |
| `clipboard_read_format` | `clipboardReadFormat` | `Clipboard.ReadFormat` | `func(transfer.Format) ([]uint8, error)` |
| `clipboard_read_html` | `clipboardReadHtml` | `Clipboard.ReadHTML` | `func() string` |
| `clipboard_read_image` | `clipboardReadImage` | `Clipboard.ReadImage` | `func() []uint8` |
| `clipboard_read_text` | `clipboardReadText` | `Clipboard.ReadText` | `func() string` |
| `clipboard_write_html` | `clipboardWriteHtml` | `Clipboard.WriteHTML` | `func(string)` |
| `clipboard_write_image` | `clipboardWriteImage` | `Clipboard.WriteImage` | `func([]uint8) error` |
| `clipboard_write_text` | `clipboardWriteText` | `Clipboard.WriteText` | `func(string)` |

## Dialog

| Python / Ruby / Perl | JS / TS / PHP | Go method | Go signature |
|---|---|---|---|
| `dialog_error` | `dialogError` | `Dialog.Error` | `func(string, string)` |
| `dialog_message` | `dialogMessage` | `Dialog.Message` | `func(mygo.MessageOptions) (mygo.MessageResult, error)` |
| `dialog_open` | `dialogOpen` | `Dialog.Open` | `func(mygo.OpenDialogOptions) ([]string, error)` |
| `dialog_save` | `dialogSave` | `Dialog.Save` | `func(mygo.SaveDialogOptions) (string, error)` |
| `dialog_save_copy` | `dialogSaveCopy` | `Dialog.SaveCopy` | `func(string, string) (string, error)` |

## Dock

| Python / Ruby / Perl | JS / TS / PHP | Go method | Go signature |
|---|---|---|---|
| `dock_badge` | `dockBadge` | `Dock.Badge` | `func() string` |
| `dock_bounce` | `dockBounce` | `Dock.Bounce` | `func(bool) int` |
| `dock_cancel_bounce` | `dockCancelBounce` | `Dock.CancelBounce` | `func(int)` |
| `dock_hide` | `dockHide` | `Dock.Hide` | `func()` |
| `dock_set_badge` | `dockSetBadge` | `Dock.SetBadge` | `func(string)` |
| `dock_set_icon` | `dockSetIcon` | `Dock.SetIcon` | `func([]uint8) error` |
| `dock_show` | `dockShow` | `Dock.Show` | `func()` |

## FocusedWindow

| Python / Ruby / Perl | JS / TS / PHP | Go method | Go signature |
|---|---|---|---|
| `focused_window` | `focusedWindow` | `FocusedWindow` | `func() *mygo.Window` |

## NewWindow

| Python / Ruby / Perl | JS / TS / PHP | Go method | Go signature |
|---|---|---|---|
| `new_window` | `newWindow` | `NewWindow` | `func(mygo.WindowOptions) *mygo.Window` |

## Off

| Python / Ruby / Perl | JS / TS / PHP | Go method | Go signature |
|---|---|---|---|
| `off` | `off` | `Off` | `func(int)` |

## Page

| Python / Ruby / Perl | JS / TS / PHP | Go method | Go signature |
|---|---|---|---|
| `page_can_go_back` | `pageCanGoBack` | `Page.CanGoBack` | `func(*mygo.Page) bool` |
| `page_can_go_forward` | `pageCanGoForward` | `Page.CanGoForward` | `func(*mygo.Page) bool` |
| `page_capture_state` | `pageCaptureState` | `Page.CaptureState` | `func(*mygo.Page, mygo.CaptureKind) mygo.CaptureState` |
| `page_close_dev_tools` | `pageCloseDevTools` | `Page.CloseDevTools` | `func(*mygo.Page)` |
| `page_eval` | `pageEval` | `Page.Eval` | `func(*mygo.Page, string) (interface {}, error)` |
| `page_find_in_page` | `pageFindInPage` | `Page.FindInPage` | `func(*mygo.Page, string, mygo.FindOptions) (mygo.FindResult, error)` |
| `page_gpu_process_id` | `pageGpuProcessId` | `Page.GPUProcessID` | `func(*mygo.Page) int` |
| `page_go_back` | `pageGoBack` | `Page.GoBack` | `func(*mygo.Page)` |
| `page_go_forward` | `pageGoForward` | `Page.GoForward` | `func(*mygo.Page)` |
| `page_is_audible` | `pageIsAudible` | `Page.IsAudible` | `func(*mygo.Page) bool` |
| `page_is_audio_muted` | `pageIsAudioMuted` | `Page.IsAudioMuted` | `func(*mygo.Page) bool` |
| `page_is_dev_tools_opened` | `pageIsDevToolsOpened` | `Page.IsDevToolsOpened` | `func(*mygo.Page) bool` |
| `page_is_loading` | `pageIsLoading` | `Page.IsLoading` | `func(*mygo.Page) bool` |
| `page_is_picture_in_picture_active` | `pageIsPictureInPictureActive` | `Page.IsPictureInPictureActive` | `func(*mygo.Page) bool` |
| `page_load_file` | `pageLoadFile` | `Page.LoadFile` | `func(*mygo.Page, string) error` |
| `page_load_html` | `pageLoadHtml` | `Page.LoadHTML` | `func(*mygo.Page, string, string)` |
| `page_load_url` | `pageLoadUrl` | `Page.LoadURL` | `func(*mygo.Page, string) error` |
| `page_on_dom_ready` | `pageOnDomReady` | `Page.OnDOMReady` | `func(*mygo.Page, func()) func()` |
| `page_on_did_finish_load` | `pageOnDidFinishLoad` | `Page.OnDidFinishLoad` | `func(*mygo.Page, func()) func()` |
| `page_open_dev_tools` | `pageOpenDevTools` | `Page.OpenDevTools` | `func(*mygo.Page)` |
| `page_print` | `pagePrint` | `Page.Print` | `func(*mygo.Page)` |
| `page_print_to_pdf` | `pagePrintToPdf` | `Page.PrintToPDF` | `func(*mygo.Page, mygo.PDFOptions) ([]uint8, error)` |
| `page_process_id` | `pageProcessId` | `Page.ProcessID` | `func(*mygo.Page) int` |
| `page_reload` | `pageReload` | `Page.Reload` | `func(*mygo.Page)` |
| `page_reload_ignoring_cache` | `pageReloadIgnoringCache` | `Page.ReloadIgnoringCache` | `func(*mygo.Page)` |
| `page_session_state` | `pageSessionState` | `Page.SessionState` | `func(*mygo.Page) ([]uint8, error)` |
| `page_set_audio_muted` | `pageSetAudioMuted` | `Page.SetAudioMuted` | `func(*mygo.Page, bool)` |
| `page_set_capture_state` | `pageSetCaptureState` | `Page.SetCaptureState` | `func(*mygo.Page, mygo.CaptureKind, mygo.CaptureState)` |
| `page_set_user_agent` | `pageSetUserAgent` | `Page.SetUserAgent` | `func(*mygo.Page, string)` |
| `page_set_zoom_factor` | `pageSetZoomFactor` | `Page.SetZoomFactor` | `func(*mygo.Page, float64)` |
| `page_stop` | `pageStop` | `Page.Stop` | `func(*mygo.Page)` |
| `page_stop_find_in_page` | `pageStopFindInPage` | `Page.StopFindInPage` | `func(*mygo.Page)` |
| `page_theme_color` | `pageThemeColor` | `Page.ThemeColor` | `func(*mygo.Page) (color.NRGBA, bool)` |
| `page_toggle_dev_tools` | `pageToggleDevTools` | `Page.ToggleDevTools` | `func(*mygo.Page)` |
| `page_toggle_picture_in_picture` | `pageTogglePictureInPicture` | `Page.TogglePictureInPicture` | `func(*mygo.Page)` |
| `page_url` | `pageUrl` | `Page.URL` | `func(*mygo.Page) string` |
| `page_user_agent` | `pageUserAgent` | `Page.UserAgent` | `func(*mygo.Page) string` |
| `page_window` | `pageWindow` | `Page.Window` | `func(*mygo.Page) *mygo.Window` |
| `page_zoom_factor` | `pageZoomFactor` | `Page.ZoomFactor` | `func(*mygo.Page) float64` |

## Screen

| Python / Ruby / Perl | JS / TS / PHP | Go method | Go signature |
|---|---|---|---|
| `screen_cursor_screen_point` | `screenCursorScreenPoint` | `Screen.CursorScreenPoint` | `func() mygo.Point` |
| `screen_display_matching` | `screenDisplayMatching` | `Screen.DisplayMatching` | `func(mygo.Rectangle) mygo.Display` |
| `screen_display_nearest_point` | `screenDisplayNearestPoint` | `Screen.DisplayNearestPoint` | `func(mygo.Point) mygo.Display` |
| `screen_displays` | `screenDisplays` | `Screen.Displays` | `func() []mygo.Display` |
| `screen_on_displays_changed` | `screenOnDisplaysChanged` | `Screen.OnDisplaysChanged` | `func(func()) func()` |
| `screen_primary_display` | `screenPrimaryDisplay` | `Screen.PrimaryDisplay` | `func() mygo.Display` |

## Shell

| Python / Ruby / Perl | JS / TS / PHP | Go method | Go signature |
|---|---|---|---|
| `shell_beep` | `shellBeep` | `Shell.Beep` | `func()` |
| `shell_default_app` | `shellDefaultApp` | `Shell.DefaultApp` | `func(string) (mygo.InstalledApp, error)` |
| `shell_file_icon` | `shellFileIcon` | `Shell.FileIcon` | `func(string, int) ([]uint8, error)` |
| `shell_installed_apps` | `shellInstalledApps` | `Shell.InstalledApps` | `func() ([]mygo.InstalledApp, error)` |
| `shell_launch_app` | `shellLaunchApp` | `Shell.LaunchApp` | `func(mygo.InstalledApp) error` |
| `shell_open_external` | `shellOpenExternal` | `Shell.OpenExternal` | `func(string) error` |
| `shell_open_path` | `shellOpenPath` | `Shell.OpenPath` | `func(string) error` |
| `shell_preview_item` | `shellPreviewItem` | `Shell.PreviewItem` | `func(string) error` |
| `shell_show_item_in_folder` | `shellShowItemInFolder` | `Shell.ShowItemInFolder` | `func(string)` |
| `shell_trash_item` | `shellTrashItem` | `Shell.TrashItem` | `func(string) error` |
| `shell_trash_item_result` | `shellTrashItemResult` | `Shell.TrashItemResult` | `func(string) (string, error)` |
| `shell_type_icon` | `shellTypeIcon` | `Shell.TypeIcon` | `func(string, int) ([]uint8, error)` |

## Theme

| Python / Ruby / Perl | JS / TS / PHP | Go method | Go signature |
|---|---|---|---|
| `theme_is_dark` | `themeIsDark` | `Theme.IsDark` | `func() bool` |
| `theme_on_updated` | `themeOnUpdated` | `Theme.OnUpdated` | `func(func()) func()` |
| `theme_preferences` | `themePreferences` | `Theme.Preferences` | `func() mygo.ThemePreferences` |
| `theme_set_gtkcss` | `themeSetGtkcss` | `Theme.SetGTKCSS` | `func(string) error` |
| `theme_set_source` | `themeSetSource` | `Theme.SetSource` | `func(mygo.ThemeSource)` |
| `theme_source` | `themeSource` | `Theme.Source` | `func() mygo.ThemeSource` |
| `theme_window_buttons` | `themeWindowButtons` | `Theme.WindowButtons` | `func() mygo.WindowButtons` |

## Window

| Python / Ruby / Perl | JS / TS / PHP | Go method | Go signature |
|---|---|---|---|
| `window_blur` | `windowBlur` | `Window.Blur` | `func(*mygo.Window)` |
| `window_bounds` | `windowBounds` | `Window.Bounds` | `func(*mygo.Window) mygo.Rectangle` |
| `window_cancel_data_drag` | `windowCancelDataDrag` | `Window.CancelDataDrag` | `func(*mygo.Window)` |
| `window_capture_page` | `windowCapturePage` | `Window.CapturePage` | `func(*mygo.Window) ([]uint8, error)` |
| `window_center` | `windowCenter` | `Window.Center` | `func(*mygo.Window)` |
| `window_close` | `windowClose` | `Window.Close` | `func(*mygo.Window)` |
| `window_content_bounds` | `windowContentBounds` | `Window.ContentBounds` | `func(*mygo.Window) mygo.Rectangle` |
| `window_content_size` | `windowContentSize` | `Window.ContentSize` | `func(*mygo.Window) (int, int)` |
| `window_corner_radius` | `windowCornerRadius` | `Window.CornerRadius` | `func(*mygo.Window) float64` |
| `window_destroy` | `windowDestroy` | `Window.Destroy` | `func(*mygo.Window)` |
| `window_flash_frame` | `windowFlashFrame` | `Window.FlashFrame` | `func(*mygo.Window, bool)` |
| `window_focus` | `windowFocus` | `Window.Focus` | `func(*mygo.Window)` |
| `window_has_shadow` | `windowHasShadow` | `Window.HasShadow` | `func(*mygo.Window) bool` |
| `window_hide` | `windowHide` | `Window.Hide` | `func(*mygo.Window)` |
| `window_id` | `windowId` | `Window.ID` | `func(*mygo.Window) int` |
| `window_ignores_mouse_events` | `windowIgnoresMouseEvents` | `Window.IgnoresMouseEvents` | `func(*mygo.Window) bool` |
| `window_invalidate` | `windowInvalidate` | `Window.Invalidate` | `func(*mygo.Window)` |
| `window_is_always_on_top` | `windowIsAlwaysOnTop` | `Window.IsAlwaysOnTop` | `func(*mygo.Window) bool` |
| `window_is_closable` | `windowIsClosable` | `Window.IsClosable` | `func(*mygo.Window) bool` |
| `window_is_destroyed` | `windowIsDestroyed` | `Window.IsDestroyed` | `func(*mygo.Window) bool` |
| `window_is_document_edited` | `windowIsDocumentEdited` | `Window.IsDocumentEdited` | `func(*mygo.Window) bool` |
| `window_is_flyout` | `windowIsFlyout` | `Window.IsFlyout` | `func(*mygo.Window) bool` |
| `window_is_focused` | `windowIsFocused` | `Window.IsFocused` | `func(*mygo.Window) bool` |
| `window_is_full_screen` | `windowIsFullScreen` | `Window.IsFullScreen` | `func(*mygo.Window) bool` |
| `window_is_maximizable` | `windowIsMaximizable` | `Window.IsMaximizable` | `func(*mygo.Window) bool` |
| `window_is_maximized` | `windowIsMaximized` | `Window.IsMaximized` | `func(*mygo.Window) bool` |
| `window_is_minimizable` | `windowIsMinimizable` | `Window.IsMinimizable` | `func(*mygo.Window) bool` |
| `window_is_minimized` | `windowIsMinimized` | `Window.IsMinimized` | `func(*mygo.Window) bool` |
| `window_is_movable` | `windowIsMovable` | `Window.IsMovable` | `func(*mygo.Window) bool` |
| `window_is_panel` | `windowIsPanel` | `Window.IsPanel` | `func(*mygo.Window) bool` |
| `window_is_resizable` | `windowIsResizable` | `Window.IsResizable` | `func(*mygo.Window) bool` |
| `window_is_visible` | `windowIsVisible` | `Window.IsVisible` | `func(*mygo.Window) bool` |
| `window_maximize` | `windowMaximize` | `Window.Maximize` | `func(*mygo.Window)` |
| `window_minimize` | `windowMinimize` | `Window.Minimize` | `func(*mygo.Window)` |
| `window_on_blur` | `windowOnBlur` | `Window.OnBlur` | `func(*mygo.Window, func()) func()` |
| `window_on_closed` | `windowOnClosed` | `Window.OnClosed` | `func(*mygo.Window, func()) func()` |
| `window_on_enter_full_screen` | `windowOnEnterFullScreen` | `Window.OnEnterFullScreen` | `func(*mygo.Window, func()) func()` |
| `window_on_focus` | `windowOnFocus` | `Window.OnFocus` | `func(*mygo.Window, func()) func()` |
| `window_on_hide` | `windowOnHide` | `Window.OnHide` | `func(*mygo.Window, func()) func()` |
| `window_on_leave_full_screen` | `windowOnLeaveFullScreen` | `Window.OnLeaveFullScreen` | `func(*mygo.Window, func()) func()` |
| `window_on_maximize` | `windowOnMaximize` | `Window.OnMaximize` | `func(*mygo.Window, func()) func()` |
| `window_on_minimize` | `windowOnMinimize` | `Window.OnMinimize` | `func(*mygo.Window, func()) func()` |
| `window_on_move` | `windowOnMove` | `Window.OnMove` | `func(*mygo.Window, func()) func()` |
| `window_on_ready_to_show` | `windowOnReadyToShow` | `Window.OnReadyToShow` | `func(*mygo.Window, func()) func()` |
| `window_on_resize` | `windowOnResize` | `Window.OnResize` | `func(*mygo.Window, func()) func()` |
| `window_on_restore` | `windowOnRestore` | `Window.OnRestore` | `func(*mygo.Window, func()) func()` |
| `window_on_show` | `windowOnShow` | `Window.OnShow` | `func(*mygo.Window, func()) func()` |
| `window_on_unmaximize` | `windowOnUnmaximize` | `Window.OnUnmaximize` | `func(*mygo.Window, func()) func()` |
| `window_opacity` | `windowOpacity` | `Window.Opacity` | `func(*mygo.Window) float64` |
| `window_parent` | `windowParent` | `Window.Parent` | `func(*mygo.Window) *mygo.Window` |
| `window_pop` | `windowPop` | `Window.Pop` | `func(*mygo.Window)` |
| `window_position` | `windowPosition` | `Window.Position` | `func(*mygo.Window) (int, int)` |
| `window_represented_file` | `windowRepresentedFile` | `Window.RepresentedFile` | `func(*mygo.Window) string` |
| `window_restore` | `windowRestore` | `Window.Restore` | `func(*mygo.Window)` |
| `window_set_active_appearance` | `windowSetActiveAppearance` | `Window.SetActiveAppearance` | `func(*mygo.Window, bool)` |
| `window_set_always_on_top` | `windowSetAlwaysOnTop` | `Window.SetAlwaysOnTop` | `func(*mygo.Window, bool)` |
| `window_set_anchor` | `windowSetAnchor` | `Window.SetAnchor` | `func(*mygo.Window, mygo.Rectangle)` |
| `window_set_aspect_ratio` | `windowSetAspectRatio` | `Window.SetAspectRatio` | `func(*mygo.Window, float64)` |
| `window_set_auto_hide_menu_bar` | `windowSetAutoHideMenuBar` | `Window.SetAutoHideMenuBar` | `func(*mygo.Window, bool)` |
| `window_set_background_color` | `windowSetBackgroundColor` | `Window.SetBackgroundColor` | `func(*mygo.Window, string) error` |
| `window_set_bounds` | `windowSetBounds` | `Window.SetBounds` | `func(*mygo.Window, mygo.Rectangle)` |
| `window_set_closable` | `windowSetClosable` | `Window.SetClosable` | `func(*mygo.Window, bool)` |
| `window_set_content_bounds` | `windowSetContentBounds` | `Window.SetContentBounds` | `func(*mygo.Window, mygo.Rectangle)` |
| `window_set_content_protection` | `windowSetContentProtection` | `Window.SetContentProtection` | `func(*mygo.Window, bool)` |
| `window_set_content_size` | `windowSetContentSize` | `Window.SetContentSize` | `func(*mygo.Window, int, int)` |
| `window_set_document_edited` | `windowSetDocumentEdited` | `Window.SetDocumentEdited` | `func(*mygo.Window, bool)` |
| `window_set_full_screen` | `windowSetFullScreen` | `Window.SetFullScreen` | `func(*mygo.Window, bool)` |
| `window_set_has_shadow` | `windowSetHasShadow` | `Window.SetHasShadow` | `func(*mygo.Window, bool)` |
| `window_set_icon` | `windowSetIcon` | `Window.SetIcon` | `func(*mygo.Window, []uint8) error` |
| `window_set_ignore_mouse_events` | `windowSetIgnoreMouseEvents` | `Window.SetIgnoreMouseEvents` | `func(*mygo.Window, bool)` |
| `window_set_input_region` | `windowSetInputRegion` | `Window.SetInputRegion` | `func(*mygo.Window, []mygo.Rectangle)` |
| `window_set_maximizable` | `windowSetMaximizable` | `Window.SetMaximizable` | `func(*mygo.Window, bool)` |
| `window_set_maximum_size` | `windowSetMaximumSize` | `Window.SetMaximumSize` | `func(*mygo.Window, int, int)` |
| `window_set_minimizable` | `windowSetMinimizable` | `Window.SetMinimizable` | `func(*mygo.Window, bool)` |
| `window_set_minimum_size` | `windowSetMinimumSize` | `Window.SetMinimumSize` | `func(*mygo.Window, int, int)` |
| `window_set_movable` | `windowSetMovable` | `Window.SetMovable` | `func(*mygo.Window, bool)` |
| `window_set_opacity` | `windowSetOpacity` | `Window.SetOpacity` | `func(*mygo.Window, float64)` |
| `window_set_position` | `windowSetPosition` | `Window.SetPosition` | `func(*mygo.Window, int, int)` |
| `window_set_progress_bar` | `windowSetProgressBar` | `Window.SetProgressBar` | `func(*mygo.Window, mygo.ProgressBar)` |
| `window_set_represented_file` | `windowSetRepresentedFile` | `Window.SetRepresentedFile` | `func(*mygo.Window, string)` |
| `window_set_resizable` | `windowSetResizable` | `Window.SetResizable` | `func(*mygo.Window, bool)` |
| `window_set_size` | `windowSetSize` | `Window.SetSize` | `func(*mygo.Window, int, int)` |
| `window_set_skip_taskbar` | `windowSetSkipTaskbar` | `Window.SetSkipTaskbar` | `func(*mygo.Window, bool)` |
| `window_set_title` | `windowSetTitle` | `Window.SetTitle` | `func(*mygo.Window, string)` |
| `window_set_vibrancy` | `windowSetVibrancy` | `Window.SetVibrancy` | `func(*mygo.Window, mygo.Vibrancy)` |
| `window_set_vibrancy_tint` | `windowSetVibrancyTint` | `Window.SetVibrancyTint` | `func(*mygo.Window, string) error` |
| `window_set_visible_on_all_workspaces` | `windowSetVisibleOnAllWorkspaces` | `Window.SetVisibleOnAllWorkspaces` | `func(*mygo.Window, bool)` |
| `window_set_window_buttons_theme` | `windowSetWindowButtonsTheme` | `Window.SetWindowButtonsTheme` | `func(*mygo.Window, mygo.ThemeSource)` |
| `window_show` | `windowShow` | `Window.Show` | `func(*mygo.Window)` |
| `window_show_inactive` | `windowShowInactive` | `Window.ShowInactive` | `func(*mygo.Window)` |
| `window_size` | `windowSize` | `Window.Size` | `func(*mygo.Window) (int, int)` |
| `window_start_data_drag` | `windowStartDataDrag` | `Window.StartDataDrag` | `func(*mygo.Window, transfer.Data, transfer.DragOptions) error` |
| `window_title` | `windowTitle` | `Window.Title` | `func(*mygo.Window) string` |
| `window_toggle_full_screen` | `windowToggleFullScreen` | `Window.ToggleFullScreen` | `func(*mygo.Window)` |
| `window_toggle_maximize` | `windowToggleMaximize` | `Window.ToggleMaximize` | `func(*mygo.Window)` |
| `window_unmaximize` | `windowUnmaximize` | `Window.Unmaximize` | `func(*mygo.Window)` |
