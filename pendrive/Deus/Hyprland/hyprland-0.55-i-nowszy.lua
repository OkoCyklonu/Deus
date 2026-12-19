-- Deus (kotek) – reguła okna dla Hyprlanda 0.55 i nowszego (konfiguracja w Lua).
-- Wklej do swojej konfiguracji Hyprlanda i przeładuj (lub wyloguj/zaloguj).
-- Najważniejsze są float i pin – jeśli Hyprland zgłosi błąd przy którejś
-- z pozostałych linijek, po prostu ją usuń.
hl.window_rule({
  name = "deus-kotek",
  match = { class = "^Deus$" },
  float = true,
  pin = true,
  border_size = 0,
  rounding = 0,
  no_shadow = true,
  no_blur = true,
  no_anim = true,
  no_initial_focus = true,
})
