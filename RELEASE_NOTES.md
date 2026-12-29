# Release Notes

> **Language / Sprache**: [Deutsch](#deutsche-release-notes) | [English](#english-release-notes)

---

## Deutsche Release Notes

### v0.10.1 (2026-12-29)

Zwei Korrekturen an der Anzeige, sonst ändert sich nichts.

- **Unsichtbare Zeichen, die die Schreibrichtung umkehren, werden entfernt.**
  Damit konnte ein Name in manchen Terminals anders aussehen, als er lautet,
  auch in der Rückfrage vor dem Löschen. Das gilt überall, wo actop Angaben
  zu Containern, Images und Volumes oder Logzeilen anzeigt. Arabische und
  hebräische Schrift bleibt erhalten.
- **Detailansicht:** Das Protokoll einer Portfreigabe wird jetzt wie alle
  anderen Angaben von Steuerzeichen befreit.

### v0.10.0 (2026-12-28)

**Wer das fertige Binary von GitHub nutzt, sollte aktualisieren:** v0.9.0
wurde mit Go 1.26.8 gebaut, dessen Standardbibliothek 13 bekannte
Schwachstellen in Teilen enthält, die actop verwendet. Dieses Release
entsteht mit mindestens Go 1.26.12, das sie behebt. Homebrew baut aus dem
Quellcode mit der eigenen Go-Version.

#### `actop update-container`

- **Laufende Container werden nie mehr ungefragt gestoppt.** Ließ sich die
  Containerliste nicht abrufen, nahm actop bisher an, dass nichts läuft,
  stoppte den Dienst ohne Rückfrage und startete die Container danach nicht
  wieder. Jetzt bricht es ab, bevor es etwas anhält.
- **Dienst und Container kommen nach jeder Unterbrechung zurück** — auch wenn
  das Terminalfenster geschlossen wird, bei Ctrl+C während des Neustarts,
  bei Ausgabe in eine Pipe und wenn schon das Stoppen fehlschlägt.
- Ctrl+C vor dem Stoppen des Dienstes bricht ab, ohne etwas zu verändern,
  auch bei der Rückfrage.

#### Logs

- **Große Logs blockieren die Oberfläche nicht mehr.** actop zeigt die letzten
  2000 Zeilen und folgt dann, statt erst das ganze Log abzuspielen.
- Zeilen über 4 KiB werden gekürzt und mit „…“ markiert. Bisher beendete eine
  Zeile über 1 MiB die Anzeige.
- Schlägt `container logs` fehl, steht der Grund da statt nur „stream ended“.
- Wer hochgescrollt hat, behält seine Stelle, während neue Zeilen eintreffen.

#### Tabellen

- **Lange Listen scrollen.** Bisher verschwand die Auswahl unter dem unteren
  Rand. `PgDn`/`PgUp` und `Ctrl+↓`/`Ctrl+↑` blättern seitenweise wie in ctop,
  `g`/`G` springen in Containers, Volumes und Images an Anfang und Ende.
- **Die Auswahl bleibt am Container**, auch wenn sich die Reihenfolge ändert.
  Verschwindet er, springt sie wie in ctop auf die erste Zeile.

#### Weiteres

- **Mehr Geheimnisse werden maskiert:** Variablen wie `GITHUB_PAT`,
  `GPG_PASSPHRASE`, `PGPASS`, `DB_PW`, Webhooks und Connection-Strings,
  Angaben wie `password=…` im Wert und bekannte Token-Formate.
- Bei getrennter Verbindung wächst die Wartezeit gleichmäßig: 2, 4, 8, 16,
  30 Sekunden. Bisher waren es gleich 4 bis 16.
- Ein Abfragefehler verschwindet aus der Kopfzeile, sobald die Abfrage wieder
  klappt.
- Aktualisiert: bubbletea 2.4.1, bubbles 2.2.2, lipgloss 2.1.1. Zum Bauen aus
  dem Quellcode ist mindestens Go 1.26.12 nötig.

---

### v0.9.0 (2026-09-10)

Die Container-Übersicht folgt jetzt ctops Tastenbelegung. **Drei Tasten
ändern ihre Bedeutung** — wer sie gewohnt ist, sollte das wissen:

- **`o` öffnet die Detailansicht** statt des Browsers; der Browser liegt auf
  **`w`**. Neu: **`→`** öffnet ebenfalls die Detailansicht, **`←`** die Logs.
- **`S` speichert die Einstellungen** — Sortierfeld, Richtung, gestoppte
  Container ein/aus und Spalten — in die `config.toml`, statt einen Container
  zu starten. Poll-Intervall, Shell und Update-Check bleiben, Kommentare in
  der Datei gehen verloren. Geschrieben wird atomar mit Rechten `600`.
- **`D` löscht in der Container-Übersicht nicht mehr.** ctop belegt die
  Taste mit einem Debug-Dump, den actop nicht hat. Container starten und
  löschen jetzt über das Aktionsmenü (`enter`). In den Tabs Volumes und
  Images löscht `D` weiterhin, mit Rückfrage.
- **`H` blendet die Kopfzeile aus und ein.** Der Hinweis auf eine getrennte
  Verbindung und Statusmeldungen bleiben dabei sichtbar.
- `X` (Stop) und `K` (Kill) bleiben — ctop belegt sie nicht.

---

### v0.8.0 (2026-09-10)

- **Aktionsmenü wie in ctop.** Jeder Eintrag zeigt seine Taste
  (`[o] single view`, `[l] log view`, `[s] stop`, `[r] restart`,
  `[X] stop + remove`, `[e] exec shell`, `[w] open in browser`, `[K] kill`,
  `[c] cancel`), und ein Tastendruck löst die Aktion aus. Das Menü bietet nur
  an, was im aktuellen Zustand geht — ein gestoppter Container zeigt
  `start` und `remove`, keine ausgegrauten Einträge mehr. Volumes und Images
  haben `[R] remove` und `[c] cancel`.
- **Neu: `restart` und `stop + remove`.** Apple Container kennt beides nicht
  als eigenen Befehl; actop stoppt und startet bzw. stoppt und löscht. Der
  zweite Schritt läuft nur, wenn der Stopp gelang.
- **Weniger Rückfragen.** Start und Restart laufen sofort, auch `S` in der
  Übersicht. Stop, Kill und Löschen fragen weiterhin nach.
- **`D` auf einem laufenden Container** stoppt ihn vor dem Löschen und sagt
  das in der Rückfrage. Bisher schlug das Löschen fehl, weil Apple Container
  laufende Container nicht ohne `--force` löscht.
- **Sortierauswahl.** `s` öffnet eine Liste aller Sortierfelder mit dem
  aktiven Feld markiert, statt blind zum nächsten zu springen.
- **`actop update-container`** aktualisiert Apple Container in einem Zug:
  Versionsprüfung auf GitHub (ist nichts zu tun, wird nichts gestoppt), Stopp
  des Container-Dienstes mit Rückfrage, sofern Container laufen, Aufruf von
  Apples Updater, Neustart des Dienstes und der zuvor laufenden Container,
  Statusbericht. Scheitert der Updater oder wird er mit Ctrl+C abgebrochen,
  kommen Dienst und Container trotzdem zurück. Der Update-Hinweis im
  System-Tab nennt jetzt diesen Befehl statt des Skriptpfads.
- **Homebrew-Formel wieder automatisch.** Der Release-Job schreibt die Formel
  jetzt mit einem SSH-Deploy-Key statt eines persönlichen Tokens. Das Token
  war seit v0.5.0 bei jedem Release leer oder ungültig; v0.5.0 bis v0.7.1
  mussten von Hand in den Tap eingetragen werden.

---

### v0.7.1 (2026-08-20)

- **Sicherheitskorrektur in der Redaction.** Verbindungszeichenketten ohne
  Benutzernamen — `redis://:passwort@host`, `amqp://:passwort@host`, das
  übliche Schema bei Redis, Celery und AMQP — wurden nicht erkannt und
  standen im Klartext in der Detailansicht, sofern der Variablenname selbst
  unverdächtig war (`CACHE_HOST`, `BROKER`).
- Ursache war ein `+` statt `*` vor dem Doppelpunkt im Wertmuster, das einen
  nicht-leeren Benutzernamen erzwang.
- Testfälle für beide Richtungen ergänzt: erkannt werden jetzt auch Schemata
  ohne Benutzernamen, unverändert sichtbar bleiben `http://host:8080/pfad`,
  `http://benutzer@host/p` und URLs mit `@` im Pfad.

---

### v0.7.0 (2026-08-04)

- Update-Hinweis beim Start: actop prüft einmal täglich, ob eine neuere
  Version von Apple Container oder von actop vorliegt, und zeigt den
  passenden Befehl an. actop installiert nichts selbst.
- Der Hinweis erscheint als Badge in der Kopfzeile und ausführlich im
  System-Tab unter `UPDATES`.
- Abschaltbar mit `updateCheck = false` in `config.toml` oder mit
  `ACTOP_NO_UPDATE_CHECK=1` für einen einzelnen Start.

---

### v0.6.1 (2026-08-03)

Reines Wartungs-Release: Am Programm selbst hat sich nichts geändert, das
Binary ist funktional identisch zu v0.6.0. Betroffen ist ausschließlich der
Release-Automatismus.

#### Behoben
- **Homebrew-Formula-Job repariert**: Der Job klont den Tap jetzt anonym — das
  Repository ist öffentlich und benötigt dafür keine Anmeldung — und
  authentifiziert nur den Push. Der in v0.6.0 eingeführte
  `http.extraheader` machte aus einem problemlosen anonymen Lesezugriff eine
  401-Antwort, woraufhin Git nach einem Benutzernamen fragte, den es in der CI
  nicht gibt. Das Token bleibt weiterhin aus `.git/config` heraus, was der
  ursprüngliche Zweck der Änderung war.
- **Aussagekräftige Meldung bei defektem Tap-Token**: Ein Secret, das nur aus
  Leerraum besteht, kam an der bisherigen Leerprüfung vorbei und scheiterte
  erst tief in Git mit einer irreführenden Meldung. Ein versehentlicher
  Zeilenumbruch wird jetzt toleriert, ein tatsächlich leeres Secret klar
  benannt. Genau daran war bereits das v0.5.0-Release gescheitert.

Die Formula für v0.6.0 wurde von Hand nachgezogen; ab diesem Release
übernimmt das wieder die Pipeline.

---

### v0.6.0 (2026-08-03)

#### Sicherheit
- **Terminal-Escape-Filter auf alle Container-Daten ausgeweitet**: Bisher wurden nur Log-Zeilen gefiltert. Jetzt laufen auch Container-IDs, Image-Referenzen, Volume-Namen und -Quellen, Env-Schlüssel und -Werte, Systemstatus-Felder sowie Status- und Fehlermeldungen durch `redact.Line`. Ein Image-Autor konnte zuvor per präpariertem Namen eine OSC-52-Sequenz (Clipboard-Schreibzugriff) oder ein Titel-Spoofing auslösen, sobald die Grid-, Detail-, Images- oder Volumes-Ansicht geöffnet wurde — ohne dass der Benutzer die Log-Ansicht je aufrufen musste. Die Filterung sitzt jetzt an den Render-Engpässen (`pad`, `safe`), damit kein neuer Aufrufpfad sie umgehen kann.
- **Bestätigungsdialoge zeigen den bereinigten Namen**: Ein mit Escape-Sequenzen aufgefüllter Name kann nicht mehr verschleiern, welcher Container, welches Volume oder welches Image gerade gelöscht werden soll.
- **Ausgabegrenze für CLI-Aufrufe**: Die Antwort der `container`-CLI wird auf 64 MiB begrenzt (stderr auf 64 KiB). Labels, Env-Einträge und Prozessargumente stammen vom Image-Autor; eine überdimensionierte JSON-Antwort lässt den Poll jetzt fehlschlagen, statt den Prozess bis zum OOM-Kill wachsen zu lassen.
- **`open`-Aufruf abgesichert**: URLs werden vor dem Öffnen auf das Schema `http`/`https` geprüft und hinter dem POSIX-`--`-Terminator übergeben. `open(1)` startet Anwendungen und Dateien ebenso bereitwillig wie einen Browser.
- **Kein Token mehr in der Git-Remote-URL**: Der Homebrew-Tap-Job übergibt das Token pro Befehl als HTTP-Header, statt es in der Klon-URL und damit in `.git/config` des Runners abzulegen.

#### Geändert
- **Charm-Stack auf v2 migriert**: Bubble Tea v1.3.10 → v2.0.8, Bubbles v1.0.0 → v2.1.1, Lip Gloss v1.1.0 → v2.0.5 (neue Modulpfade unter `charm.land/`). Der v1-Zweig erhält keine neuen Funktionen mehr. Umgestellt wurden das View-Protokoll (`View() tea.View`, Alt-Screen als View-Feld), die Tastenbehandlung (`tea.KeyPressMsg` statt des jetzt release-umfassenden `tea.KeyMsg`) und die Viewport-Initialisierung.
- **Alle indirekten Abhängigkeiten aktualisiert**; `golang.org/x/text` (v0.3.8) entfällt vollständig.

#### Behoben
- **Absturz der Oberfläche bei eintreffender Log-Zeile ohne aktive Sitzung**: Eine noch unterwegs befindliche Zeile führte nach dem Schließen der Log-Ansicht zu einer Nil-Dereferenz.
- **Blockierende Oberfläche beim Beenden von Log-Sitzungen**: Hinterließ ein CLI-Aufruf Kindprozesse, die die geerbten Pipes offen hielten, wartete `Wait` unbegrenzt — im Log-Pfad direkt in der Update-Schleife. Alle Kommandos haben jetzt eine `WaitDelay`-Schranke.
- **Spaltenumschaltung mit der Leertaste** (`c`-Dialog): funktionierte nach der v2-Umstellung nicht mehr, da die Leertaste jetzt als `"space"` gemeldet wird.
- **Spaltenbreiten bei Umlauten und Sonderzeichen**: Die Breite wurde in Bytes statt in Zeichen gemessen, wodurch Namen mit Umlauten die Tabelle verschoben.

#### Qualität
- **Testabdeckung von rund 40 % auf 61 % erhöht**: `config` von 0 % auf 90 % (inklusive der Shell-Allowlist, der einzigen Prüfschicht vor `exec`), `cli` von 12 % auf 35 %, `ui` von 50 % auf 63 %. Neu hinzugekommen ist ein End-to-End-Test, der das echte Bubble-Tea-Programm startet, einen Frame rendert und beendet.
- **CI verschärft**: `go test` läuft jetzt mit Race-Detektor und Coverage-Auswertung; `golangci-lint` um `gosec` und `gocritic` ergänzt.

---

### v0.5.0 (2026-07-05)

#### Geändert
- **Aktionsmenü im ctop-Stil überarbeitet**: feste Eintragsliste in konstanter Reihenfolge (Details, Logs, Shell, Open URL, Start, Stop, Kill, Delete, Cancel); nicht anwendbare Einträge werden ausgegraut und vom Cursor übersprungen statt ausgeblendet — kein Springen der Liste mehr. Schlichte Optik ohne Hotkey-Spalte, Separator und Fußzeile; expliziter Cancel-Eintrag. Direkte Hotkeys im Grid bleiben unverändert.

#### Neue Features
- **Aktionsmenü in allen Tabs**: `enter` öffnet jetzt auch bei Volumes und Images ein Menü (Delete mit Rückfrage — bei Volumes inkl. Datenverlust-Warnung — und Cancel)

---

### v0.4.0 (2026-07-04)

#### Neue Features
- **Container-Aktionsmenü** (`enter`, ctop-Stil): zentriertes Panel mit zustandsabhängigen Aktionen — laufend: Details, Logs, Shell, Open URL (falls Port/IP), Stop, Kill, Delete; gestoppt: Details, Logs, Start, Delete. Navigation mit `j/k/↑/↓`, Auswahl per `enter` oder Aktions-Hotkey, `esc` schließt. Destruktive Aktionen behalten den Bestätigungsdialog; die direkten Grid-Hotkeys bleiben erhalten.

---

### v0.3.1 (2026-07-04)

#### Sicherheit
- **Terminal-Escape-Filter für Container-Logs**: Log-Zeilen werden vor dem Rendern von ANSI-/OSC-Sequenzen und Steuerzeichen befreit (neues `redact.Line`); verhindert Clipboard-Manipulation (OSC 52), Titel-Spoofing und Terminal-Abfragen durch bösartige Container-Ausgaben
- **Erweiterte Secret-Redaction**: Env-Variablen wie `DB_PASS`, `MYSQL_PWD`, `STRIPE_KEY`, `SIGNING_KEY`, `KEY_FILE` werden jetzt ebenfalls maskiert (tokenbasierte `PASS`/`PWD`/`KEY`-Erkennung, `COMPASS_URL`/`KEYBOARD_LAYOUT` bleiben sichtbar)
- **Argument-Injection-Härtung**: Alle Container-/Volume-/Image-Namen werden mit POSIX-`--`-Terminator an die `container`-CLI übergeben (inspect, start, stop, kill, delete, logs, exec, volume/image delete); Namen mit führendem `-` können nicht mehr als Flags interpretiert werden

---

### v0.3.0 (2026-07-04)

#### Neue Features
- **System-Tab** (`4`): API-Server-Status und -Version, App-Root, Ressourcen-Zähler (Container mit Running-Anteil, Volumes, Images), allokierte Volume-Gesamtgröße und Host-Infos
- **Spalten-Konfiguration**: `columns`-Liste in der config.toml bestimmt Auswahl und Reihenfolge der Grid-Spalten (`name` ist immer aktiv, unbekannte Keys werden ignoriert); Toggle-Screen per `c` für Session-Änderungen
- **Browser-Open** (`o`): öffnet die erste published TCP-Port-URL (`http://localhost:<hostPort>`, macOS-Port-Forwarding) bzw. als Fallback die Container-IP im Standard-Browser; published Ports werden zusätzlich in der Detail-Ansicht angezeigt

#### Intern
- `publishedPorts`-Schema gegen die echte CLI verifiziert (Wegwerf-Container mit `-p`), Fixture aktualisiert
- Spalten-Registry mit Keys (`name`…`ip`) statt fixer Liste — Grundlage für spätere Persistenz aus der TUI
- Neue Tests: View-Rendering aller Tabs, resolveColumns-Validierung, Spalten-Toggle, WebURL-Konstruktion (tcp/udp/ohne Ports), Ports-Fixture-Parsing

---

### v0.2.0 (2026-07-04)

#### Neue Features
- **Volumes-Tab** (`2`): Alle Named Volumes mit Format, Größe, Erstellungsdatum und Quellpfad; Löschen mit Rückfrage (`D`) — inkl. Warnung, dass Volume-Daten verloren gehen
- **Images-Tab** (`3`): Alle lokalen Images mit Referenz, Digest, Erstellungsdatum und Varianten-Anzahl; Löschen mit Rückfrage (`D`)
- **Tab-Navigation**: `tab` wechselt zyklisch, `1`–`3` springt direkt; Tab-Leiste im Header; Tab-Tasten werden während der Filter-Eingabe nicht abgefangen
- **Sparklines**: Neue `HIST`-Spalte im Container-Grid (CPU-Verlauf, 12 Samples); Detail-Ansicht zeigt CPU- und Speicher-Verlauf der letzten ~2 Minuten (60 Samples, Block-Glyphen `▁▂▃▄▅▆▇█`)

#### Intern
- `metrics.RingBuffer` (fixe Größe, Wrap-around) mit Tests; History übersteht Listen-Refreshes
- Runen-bewusstes Spalten-Padding (Sparkline-Glyphen und Umlaute sind Multi-Byte)
- Generischer Confirm-Dialog (ein Screen für Container-/Volume-/Image-Aktionen)
- Neue Fixtures (`volumes.json`, `images.json`) und UI-Tests für Tab-Wechsel, Filter-Schutz und Volume-Delete

---

### v0.1.0 (2026-07-03)

Erstes Release — ctop-ähnliche Terminal-UI für Apple Container (macOS 26, Apple Silicon).

#### Neue Features
- **Kompakt-Grid** mit Live-Metriken: Name, State, CPU %, Speicher (Nutzung/Limit), Netzwerk- und Block-I/O-Raten, PIDs, Uptime, Container-IP — per JSON-Polling der `container`-CLI (konstant 2 Subprozess-Aufrufe pro Tick, Intervall konfigurierbar)
- **Lifecycle-Aktionen** mit Bestätigungsdialog: Start, Stop, Kill, Delete
- **Logs-Viewer** (`container logs --follow` als Stream in der TUI, 2000-Zeilen-Puffer)
- **Exec-Shell** in den Container (Auto-Erkennung fish→zsh→bash→sh, Shell-Whitelist)
- **Detail-Ansicht** mit Konfiguration und Env-Variablen — Credential-artige Werte und Connection-Strings werden als `[REDACTED]` maskiert
- **Sortieren** (8 Felder), **Filtern** (Name/Image), gestoppte Container ein-/ausblendbar
- **Verbindungs-Resilienz**: Erkennung „API-Server down" mit exponentiellem Backoff (2s→30s), Stale-Daten-Anzeige und manuellem Retry (`r`)
- **TOML-Konfiguration** unter `~/.config/actop/config.toml`

#### Intern
- Stack: Go 1.26 + Bubble Tea / Bubbles / Lipgloss (Charm)
- CI: GitHub Actions mit SHA-gepinnten Actions, blockierendem govulncheck, Dependabot (gomod/github-actions)
- Tests: Metrics-Delta-Engine, Redaction, JSON-Parsing gegen echte (anonymisierte) CLI-Fixtures, UI-Model-Tests mit Mock-Client

---

## English Release Notes

### v0.10.1 (2026-12-29)

Two display fixes, nothing else changes.

- **Invisible characters that reverse the writing direction are removed.**
  In some terminals they could make a name look different from what it is,
  even in the prompt before deleting. This applies wherever actop shows
  container, image and volume details or log lines. Arabic and Hebrew text
  is kept.
- **Detail view:** the protocol of a published port is now stripped of
  control characters like every other value.

### v0.10.0 (2026-12-28)

**If you use the prebuilt binary from GitHub, please update:** v0.9.0 was
built with Go 1.26.8, whose standard library has 13 known vulnerabilities in
parts that actop uses. This release is built with Go 1.26.12 or newer, which
fixes them. Homebrew builds from source with its own Go version.

#### `actop update-container`

- **Running containers are never stopped unasked.** When the container list
  could not be read, actop used to assume that nothing was running, stopped
  the service without asking and did not start the containers again. It now
  gives up before stopping anything.
- **The service and the containers come back after any interruption** — also
  when the terminal window is closed, on Ctrl+C during the restart, with the
  output piped, and when stopping the service fails in the first place.
- Ctrl+C before the service stop ends the command without changing anything,
  including at the prompt.

#### Logs

- **Large logs no longer block the interface.** actop shows the last 2000
  lines and then follows, instead of replaying the whole log first.
- Lines over 4 KiB are cut and marked with "…". A line over 1 MiB used to end
  the view.
- If `container logs` fails, the reason is shown instead of just "stream
  ended".
- A view that was scrolled up keeps its place while new lines arrive.

#### Tables

- **Long lists scroll.** The selection used to disappear below the bottom
  edge. `PgDn`/`PgUp` and `Ctrl+↓`/`Ctrl+↑` move by page as in ctop, `g`/`G`
  jump to the start and end in containers, volumes and images.
- **The selection stays with its container** when the order changes. If the
  container is gone, it returns to the first row, as in ctop.

#### Also

- **More secrets are masked:** variables such as `GITHUB_PAT`,
  `GPG_PASSPHRASE`, `PGPASS`, `DB_PW`, webhooks and connection strings,
  settings like `password=…` inside a value, and well-known token formats.
- While disconnected, the wait between retries grows steadily: 2, 4, 8, 16,
  30 seconds. It used to start at 4 to 16.
- A poll error leaves the header as soon as that poll works again.
- Updated: bubbletea 2.4.1, bubbles 2.2.2, lipgloss 2.1.1. Building from
  source needs Go 1.26.12 or newer.

---

### v0.9.0 (2026-09-10)

The container grid now follows ctop's key bindings. **Three keys change
meaning** — worth knowing if you are used to them:

- **`o` opens the single view** instead of the browser; the browser moved to
  **`w`**. New: **`→`** also opens the single view, **`←`** the logs.
- **`S` saves the settings** — sort field, order, stopped containers on/off
  and columns — to `config.toml` instead of starting a container. Poll
  interval, shell and update check are kept; comments in the file are lost.
  The file is written atomically with mode `600`.
- **`D` no longer deletes in the container grid.** ctop binds it to a debug
  dump that actop does not have. Containers are started and deleted through
  the action menu (`enter`). On the volumes and images tabs `D` still
  deletes, with confirmation.
- **`H` toggles the header.** The disconnected warning and status messages
  stay visible.
- `X` (stop) and `K` (kill) stay — ctop leaves them unbound.

---

### v0.8.0 (2026-09-10)

- **Action menu as in ctop.** Every entry shows its key (`[o] single view`,
  `[l] log view`, `[s] stop`, `[r] restart`, `[X] stop + remove`,
  `[e] exec shell`, `[w] open in browser`, `[K] kill`, `[c] cancel`), and one
  key press runs it. The menu offers only what applies to the current state —
  a stopped container shows `start` and `remove`, no more dimmed entries.
  Volumes and images have `[R] remove` and `[c] cancel`.
- **New: `restart` and `stop + remove`.** Apple Container has no command for
  either; actop stops and starts, or stops and deletes. The second step only
  runs when the stop succeeded.
- **Fewer confirmations.** Start and restart run at once, `S` in the grid
  included. Stop, kill and delete still ask first.
- **`D` on a running container** stops it before deleting and says so in the
  prompt. Until now the delete failed, because Apple Container refuses to
  delete a running container without `--force`.
- **Sort selection.** `s` opens a list of all sort fields with the active one
  marked, instead of jumping blindly to the next.
- **`actop update-container`** updates Apple Container in one go: a version
  check on GitHub (nothing is stopped when there is nothing to do), stopping
  the container service — with a question if containers are running —,
  Apple's updater, restarting the service and the containers that were
  running, and a status report. If the updater fails or is interrupted with
  Ctrl+C, the service and the containers still come back. The update hint in
  the system tab now names this command instead of the script path.
- **Homebrew formula automated again.** The release job now writes the
  formula with an SSH deploy key instead of a personal token. The token had
  been empty or invalid for every release since v0.5.0; v0.5.0 through
  v0.7.1 had to be entered into the tap by hand.

---

### v0.7.1 (2026-08-20)

- **Security fix in redaction.** Connection strings without a user part —
  `redis://:password@host`, `amqp://:password@host`, the usual shape for
  Redis, Celery and AMQP — were not recognised and appeared in clear text in
  the detail view whenever the variable name itself looked harmless
  (`CACHE_HOST`, `BROKER`).
- The cause was a `+` instead of a `*` before the colon in the value pattern,
  which required a non-empty user name.
- Test cases added for both directions: schemes without a user part are now
  caught, while `http://host:8080/path`, `http://user@host/p` and URLs with an
  `@` in the path stay visible.

---

### v0.7.0 (2026-08-04)

- Start-up update hint: actop checks once a day whether a newer Apple
  Container or actop release exists and shows the command that installs it.
  actop never installs anything itself.
- The hint appears as a badge in the header and in full under `UPDATES` in
  the system tab.
- Opt out with `updateCheck = false` in `config.toml`, or with
  `ACTOP_NO_UPDATE_CHECK=1` for a single run.

---

### v0.6.1 (2026-08-03)

Maintenance release only: nothing about the program itself changed, and the
binary is functionally identical to v0.6.0. This concerns the release
automation exclusively.

#### Fixed
- **Homebrew formula job repaired**: the job now clones the tap anonymously —
  the repository is public and needs no credentials for that — and
  authenticates only the push. The `http.extraheader` introduced in v0.6.0
  turned what would have been a fine anonymous read into a 401, after which
  git asked for a username that does not exist in CI. The token still stays
  out of `.git/config`, which was the point of the original change.
- **Meaningful message for a broken tap token**: a secret consisting only of
  whitespace slipped past the previous emptiness check and failed deep inside
  git with a misleading message. A stray newline is now tolerated and a truly
  empty secret is named as such. This is what had already broken the v0.5.0
  release.

The v0.6.0 formula was updated by hand; from this release on the pipeline
handles it again.

---

### v0.6.0 (2026-08-03)

#### Security
- **Terminal escape filtering extended to all container data**: previously only log lines were filtered. Container IDs, image references, volume names and sources, env keys and values, system status fields, and status and error messages now all pass through `redact.Line`. An image author could previously use a crafted name to trigger an OSC 52 sequence (clipboard write) or title spoofing the moment the grid, detail, images or volumes view was opened — the user never had to visit the logs view. Filtering now sits at the render choke points (`pad`, `safe`) so no new call path can bypass it.
- **Confirmation dialogs show the sanitized name**: a name padded with escape sequences can no longer obscure which container, volume or image is about to be deleted.
- **Output limit for CLI calls**: responses from the `container` CLI are capped at 64 MiB (stderr at 64 KiB). Labels, env entries and process arguments come from the image author; an oversized JSON response now fails the poll instead of growing the process until the OS kills it.
- **`open` invocation hardened**: URLs are verified to use the `http`/`https` scheme and passed behind the POSIX `--` terminator. `open(1)` launches applications and files just as readily as a browser.
- **No more token in the git remote URL**: the Homebrew tap job passes the token as a per-command HTTP header instead of embedding it in the clone URL, where it would persist in the runner's `.git/config`.

#### Changed
- **Charm stack migrated to v2**: Bubble Tea v1.3.10 → v2.0.8, Bubbles v1.0.0 → v2.1.1, Lip Gloss v1.1.0 → v2.0.5 (new module paths under `charm.land/`). The v1 branch no longer receives new features. This covers the view protocol (`View() tea.View`, alt-screen as a view field), key handling (`tea.KeyPressMsg` instead of the now release-inclusive `tea.KeyMsg`), and viewport initialization.
- **All indirect dependencies updated**; `golang.org/x/text` (v0.3.8) is gone entirely.

#### Fixed
- **UI crash on a log line arriving without an active session**: a line still in flight caused a nil dereference after the logs view was closed.
- **UI stall when ending log sessions**: if a CLI call left child processes holding the inherited pipes open, `Wait` blocked indefinitely — in the log path, directly inside the update loop. All commands now carry a `WaitDelay` bound.
- **Column toggling with the space bar** (`c` dialog): broke in the v2 migration because the space bar is now reported as `"space"`.
- **Column widths with umlauts and special characters**: width was measured in bytes rather than characters, so names with umlauts shifted the table.

#### Quality
- **Test coverage raised from roughly 40% to 61%**: `config` from 0% to 90% (including the shell allowlist, the only validation layer before `exec`), `cli` from 12% to 35%, `ui` from 50% to 63%. Added an end-to-end test that boots the real Bubble Tea program, renders a frame and quits.
- **CI tightened**: `go test` now runs with the race detector and coverage reporting; `golangci-lint` gained `gosec` and `gocritic`.

---

### v0.5.0 (2026-07-05)

#### Changed
- **Action menu reworked in ctop style**: fixed entry list in constant order (Details, Logs, Shell, Open URL, Start, Stop, Kill, Delete, Cancel); inapplicable entries are dimmed and skipped by the cursor instead of hidden — the list no longer shifts. Plain look without hotkey column, separator and footer; explicit Cancel entry. Direct grid hotkeys remain unchanged.

#### Added
- **Action menu on all tabs**: `enter` now also opens a menu on volumes and images (delete with confirmation — including the data-loss warning for volumes — and Cancel)

---

### v0.4.0 (2026-07-04)

#### Added
- **Container action menu** (`enter`, ctop-style): centered panel with state-filtered actions — running: Details, Logs, Shell, Open URL (if port/IP), Stop, Kill, Delete; stopped: Details, Logs, Start, Delete. Navigate with `j/k/↑/↓`, select via `enter` or the action hotkey, `esc` closes. Destructive actions keep the confirmation dialog; direct grid hotkeys remain available.

---

### v0.3.1 (2026-07-04)

#### Security
- **Terminal escape filtering for container logs**: log lines are stripped of ANSI/OSC sequences and control characters before rendering (new `redact.Line`); prevents clipboard manipulation (OSC 52), title spoofing and terminal queries from malicious container output
- **Extended secret redaction**: env variables such as `DB_PASS`, `MYSQL_PWD`, `STRIPE_KEY`, `SIGNING_KEY`, `KEY_FILE` are now masked as well (token-based `PASS`/`PWD`/`KEY` matching; `COMPASS_URL`/`KEYBOARD_LAYOUT` stay visible)
- **Argument injection hardening**: all container/volume/image names are passed to the `container` CLI behind the POSIX `--` terminator (inspect, start, stop, kill, delete, logs, exec, volume/image delete); names starting with `-` can no longer be parsed as flags

---

### v0.3.0 (2026-07-04)

#### Added
- **System tab** (`4`): API server status and version, app root, resource counters (containers with running share, volumes, images), total allocated volume size and host info
- **Column configuration**: the `columns` list in config.toml controls selection and order of grid columns (`name` is always on, unknown keys are ignored); toggle screen via `c` for session changes
- **Browser-open** (`o`): opens the first published TCP port URL (`http://localhost:<hostPort>`, macOS port forwarding) or, as fallback, the container IP in the default browser; published ports are also shown in the detail view

#### Internal
- `publishedPorts` schema verified against the real CLI (throwaway container with `-p`), fixture refreshed
- Column registry keyed by name (`name`…`ip`) instead of a fixed list — groundwork for future in-TUI persistence
- New tests: view rendering of all tabs, resolveColumns validation, column toggle, WebURL construction (tcp/udp/no ports), ports fixture parsing

---

### v0.2.0 (2026-07-04)

#### Added
- **Volumes tab** (`2`): all named volumes with format, size, creation date and source path; delete with confirmation (`D`) — including a warning that volume data is lost
- **Images tab** (`3`): all local images with reference, digest, creation date and variant count; delete with confirmation (`D`)
- **Tab navigation**: `tab` cycles, `1`–`3` jumps directly; tab bar in the header; tab keys are not hijacked while typing in the filter
- **Sparklines**: new `HIST` column in the container grid (CPU trend, 12 samples); the detail view shows CPU and memory history of the last ~2 minutes (60 samples, block glyphs `▁▂▃▄▅▆▇█`)

#### Internal
- `metrics.RingBuffer` (fixed size, wrap-around) with tests; history survives list refreshes
- Rune-aware column padding (sparkline glyphs and umlauts are multi-byte)
- Generic confirm dialog (one screen for container/volume/image actions)
- New fixtures (`volumes.json`, `images.json`) and UI tests for tab switching, filter guarding and volume delete

---

### v0.1.0 (2026-07-03)

Initial release — ctop-like terminal UI for Apple Container (macOS 26, Apple silicon).

#### Added
- **Compact grid** with live metrics: name, state, CPU %, memory (usage/limit), network and block I/O rates, PIDs, uptime, container IP — via JSON polling of the `container` CLI (a constant 2 subprocess calls per tick, configurable interval)
- **Lifecycle actions** with confirmation dialog: start, stop, kill, delete
- **Logs viewer** (`container logs --follow` streamed into the TUI, 2000-line buffer)
- **Exec shell** into the container (auto-detection fish→zsh→bash→sh, shell whitelist)
- **Detail view** with configuration and env variables — credential-like values and connection strings are masked as `[REDACTED]`
- **Sorting** (8 fields), **filtering** (name/image), toggle for stopped containers
- **Connection resilience**: "API server down" detection with exponential backoff (2s→30s), stale-data display and manual retry (`r`)
- **TOML configuration** at `~/.config/actop/config.toml`

#### Internal
- Stack: Go 1.26 + Bubble Tea / Bubbles / Lipgloss (Charm)
- CI: GitHub Actions with SHA-pinned actions, blocking govulncheck, Dependabot (gomod/github-actions)
- Tests: metrics delta engine, redaction, JSON parsing against real (anonymized) CLI fixtures, UI model tests with mock client
