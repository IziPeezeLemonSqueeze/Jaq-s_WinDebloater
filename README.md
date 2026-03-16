# Jaq's Win Debloater

Jaq's Win Debloater e una utility da terminale scritta in Go per alleggerire Windows tramite un profilo JSON configurabile. L'app carica una lista di app UWP, servizi, task schedulati e chiavi di registro, ti lascia scegliere cosa disattivare o rimuovere da una TUI interattiva, poi esegue i comandi nell'ordine previsto.

Il progetto e pensato per chi vuole un debloating piu controllato rispetto a script monolitici: il comportamento e guidato da dati, il profilo e modificabile, e ogni voce porta con se descrizione, livello di rischio, ripristinabilita e comandi associati.

## Cosa fa

- Carica un file di configurazione JSON con le azioni di debloating.
- Mostra una TUI basata su Bubble Tea per selezionare categorie e voci.
- Salva nel profilo i flag `exec` delle voci scelte prima dell'esecuzione.
- Esegue comandi PowerShell e `reg.exe` per applicare le modifiche.
- Organizza il lavoro per categorie: `UWP`, `Services`, `Registry`, `Tasks`.

## Profilo incluso

Il `profile.json` incluso nel repository contiene attualmente:

- 46 voci UWP
- 31 servizi
- 22 task schedulati
- 26 modifiche di registro
- 1 tweak definito a schema

Esempi di voci presenti:

- UWP: `Microsoft.BingNews`, `Microsoft.BingWeather`, `Microsoft.GetHelp`
- Services: `DiagTrack`, `dmwappushservice`, `SysMain`, `WSearch`
- Tasks: `Microsoft Compatibility Appraiser`, `ProgramDataUpdater`
- Registry: `AllowTelemetry`, `LimitDiagnosticLogCollection`

## Requisiti

- Windows
- PowerShell
- Privilegi amministrativi per applicare la maggior parte delle modifiche
- Go `1.25.6` se vuoi compilare dai sorgenti

## Build

```powershell
go build -o Jaqs_WinDebloat.exe .
```

## Avvio rapido

Esegui il programma da una console aperta come amministratore:

```powershell
.\Jaqs_WinDebloat.exe --config .\profile.json
```

## Flusso di utilizzo

1. Il programma legge il file passato con `--config`.
2. Mostra le macro-categorie disponibili.
3. Per ogni categoria scelta, apre un sottomenu con le singole voci.
4. Aggiorna il profilo impostando `exec=true` solo sugli elementi selezionati.
5. Esegue i comandi in sequenza.

Ordine di esecuzione attuale:

1. `uwp`
2. `services`
3. `registry`
4. `task`

## Controlli TUI

- `Up` / `k`: sposta il cursore verso l'alto
- `Down` / `j`: sposta il cursore verso il basso
- `Space`: seleziona o deseleziona una voce
- `a`: seleziona tutto nel menu corrente
- `Enter`: conferma e passa allo step successivo
- `q` o `Ctrl+C`: esce dall'app

## Formato del profilo

Ogni voce del profilo contiene metadati e comandi eseguibili. La struttura generale e questa:

```json
{
  "uwp": [
    {
      "name": "Microsoft.BingNews",
      "description": "Descrizione della voce",
      "command": [
        "Get-AppxPackage -AllUsers -Name 'Microsoft.BingNews' | Remove-AppxPackage"
      ],
      "restore_command": [],
      "risk": "low",
      "reboot_required": false,
      "restorable": false,
      "exec": true
    }
  ],
  "services": [],
  "tasks": [],
  "registry": [],
  "tweaks": []
}
```

Campi utili:

- `command`: comandi eseguiti durante il debloating
- `restore_command`: comandi previsti per il ripristino
- `risk`: livello di rischio dichiarato dalla voce
- `restorable`: indica se la voce puo essere ripristinata
- `exec`: flag effettivamente usato dal programma per decidere cosa lanciare

## Struttura del progetto

- `main.go`: parsing argomenti, bootstrap app e lancio TUI
- `choiceProfile.go`: logica di navigazione e selezione nella TUI
- `loader.go`: caricamento e salvataggio del profilo JSON
- `debloat.go`: trigger del salvataggio e dell'esecuzione
- `profile.go`: definizione delle struct del profilo
- `profile.json`: configurazione di esempio inclusa

## Limiti attuali

Il README descrive il comportamento reale del codice presente oggi. In particolare:

- `--restore` e presente come flag ma non ha ancora un flusso implementato
- `--dry-run` viene letto ma non modifica l'esecuzione
- la sezione `tweaks` esiste nel modello dati ma non e ancora esposta nella TUI ne eseguita
- il controllo admin attualmente stampa un avviso, ma non blocca davvero l'esecuzione

## Nota operativa

Questo strumento applica modifiche di sistema. Prima di usarlo in modo aggressivo conviene:

- testarlo su una VM o su una macchina non critica
- rivedere il contenuto di `profile.json`
- mantenere un backup o un punto di ripristino del sistema

## Obiettivo del progetto

L'obiettivo di Jaq's Win Debloater non e solo "rimuovere roba", ma rendere il debloating piu leggibile, selettivo e mantenibile: configurazione esplicita, interfaccia semplice, e un profilo che puo evolvere senza riscrivere la logica del programma.
