# CSV: Tegenrekening samenvoegen

Dit kleine Go-programma leest een CSV-bestand met `;` als scheidingsteken en voegt de kolommen `Tegenrekeningnummer` en `Tegenrekeninghouder` samen tot één kolom `Tegenrekening`. Alle overige kolommen blijven behouden en de uitvoer wordt geschreven naar een nieuw bestand met de suffix `_samengevoegde_rekeninghouder`.

## Bedoeld gebruik

Dit script is bedoeld om banktransactie-exportbestanden aan te passen ter voorbereiding op import in [Actual Budget](https://actualbudget.org/). Na het uitvoeren van dit script moet u het resulterende bestand zelf importeren in Actual Budget. **Dit script voert de import niet uit; het bereidt alleen de gegevens voor.**

## Downloaden van een kant-en-klare binary

Als u niet bekend bent met Go, kunt u eenvoudig het juiste programma voor uw besturingssysteem downloaden van de Releases-pagina van de GitHub-repository:

1. Ga naar het [Releases-gedeelte](https://github.com/StephenBrown2/merge-account-number-name/releases) van de repository op GitHub.
2. Download het bestand dat past bij uw besturingssysteem:
   - Windows: `merge-account-number-name-windows-amd64.exe` of `merge-account-number-name-windows-arm64.exe`
   - macOS: `merge-account-number-name-darwin-amd64` of `merge-account-number-name-darwin-arm64`
   - Linux: `merge-account-number-name-linux-amd64` of `merge-account-number-name-linux-arm64`
3. Zet het bestand ergens handig neer (bijvoorbeeld op uw Bureaublad of in Documenten).
4. Open een terminal (of Opdrachtprompt op Windows), ga naar de map, en voer uit:
   - Op Windows:

     ```cmd
     merge-account-number-name-windows-amd64.exe --in uwbestand.csv
     ```

   - Op macOS/Linux:

     ```bash
     ./merge-account-number-name-linux-amd64 --in uwbestand.csv
     # of voor macOS
     ./merge-account-number-name-darwin-amd64 --in uwbestand.csv
     ```

U heeft hiervoor geen Go-installatie nodig.

## Cross-compileren voor alle platformen

Gebruik het bestaande script `build-all.sh` in de repository om binaries te bouwen voor Windows, macOS en Linux (amd64/arm64). Het script schrijft alle uitvoerbestanden naar de map `dist/`.

Gebruik (het script is mogelijk al uitvoerbaar; zo niet, voer eerst chmod uit):

```bash
chmod +x build-all.sh
./build-all.sh
```

De gegenereerde bestanden worden geplaatst in `dist/`.

## Installatie

Om het programma wereldwijd te installeren (vereist Go 1.25+):

```bash
go install github.com/StephenBrown2/merge-account-number-name@latest
```

## Lokaal bouwen

Om lokaal een uitvoerbaar bestand te bouwen in de huidige map:

```bash
go build
```

## Gebruik

- Vereiste: Go 1.25+

Voer het programma uit met:

```bash
go run . --in pad/naar/bestand.csv
```

Optioneel kunt u een eigen scheidingsteken kiezen en/of een expliciet uitvoerpad:

```bash
go run . --in pad/naar/bestand.csv --out pad/naar/bestand_samengevoegde_rekeninghouder.csv --delim ';'
```

## Gedrag

- Verwacht kolomnamen: `Tegenrekeningnummer` en `Tegenrekeninghouder` in de header.
- De nieuwe kolom `Tegenrekening` komt op de positie van `Tegenrekeningnummer` en `Tegenrekeninghouder` vervalt.
- De samengevoegde waarde is: `<Tegenrekeningnummer> <spatie> <Tegenrekeninghouder>`. Lege delen worden automatisch genegeerd aan de randen.
- Invoer en uitvoer gebruiken standaard `;` als scheidingsteken. Via `--delim` is dit instelbaar.
- Fouten en meldingen zijn in het Nederlands.

## Voorbeeld

Invoer (header ingekort):

```csv
...;Tegenrekeningnummer;Tegenrekeninghouder;...
...;NL12TEST08273723;CCV*TestExampleName;...
```

Uitvoer (header ingekort):

```csv
...;Tegenrekening;...
...;NL12TEST08273723 CCV*TestExampleName;...
```
