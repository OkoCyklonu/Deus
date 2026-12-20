-- Deus (kotek) – reguła okna dla Hyprlanda 0.55 i nowszego (konfiguracja w Lua).
-- Także Omarchy 4. Wklej na sam koniec pliku ~/.config/hypr/hyprland.lua
-- i wyloguj się oraz zaloguj.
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

-- Automatyczne uruchamianie kotka po zalogowaniu (opcjonalnie; najpierw raz
-- uruchom Linux/uruchom.sh, żeby kotek się zainstalował, potem usuń "-- "
-- z początku trzech linijek niżej):
-- hl.on("hyprland.start", function()
--   hl.exec_cmd("~/.local/share/deus/deus")
-- end)
