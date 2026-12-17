![demo](assets/demo.gif)

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

# ![logo](assets/logo.svg) ARA 1316 · Guía de Archivos Personales

> Un álbum narrado que convierte piezas del archivo personal en una ruta de historias — capítulos por década, destacados, personas recurrentes y preguntas para contarlo bien.

Interfaz en inglés (predeterminado), portugués y español — usa el selector EN/PT/ES; tu preferencia se guarda en localStorage.

## Qué hace

El Guia de Arquivos Pessoais ("conta histórias e roteiros de arquivos pessoais") ordena piezas del archivo en una ruta cronológica, las agrupa en capítulos por década con preguntas narrativas, estima el tiempo de relato y destaca destacados y personas, lugares y temas recurrentes.

- Ruta cronológica de historias con intervalos en años entre paradas
- Capítulos por década con preguntas narrativas (apertura, giro, eco, cierre)
- Estimación del tiempo de relato y destacados por peso emocional
- Personas/lugares/temas recurrentes; interfaz álbum narrado trilingüe (EN predeterminado / PT / ES), azul cielo

## Demo determinista (sin conexión, datos ficticios, fecha de referencia 2026-12-17)

```bash
./bin/ara1316 demo
```

```text
ARA 1316 — Personal Archive Guide (demo, 2026-12-17)
- 1968 A chegada à cidade       Porto Azul · 3 min * [Lina, Tomás]
- 1971 O primeiro emprego       Porto Azul · 3 min [Tomás]
- 1976 A casa do quintal        Bairro das Flores · 3 min [Lina, Tomás, Rita]
- 1984 O quintal das festas     Bairro das Flores · 3 min * [Lina, Rita, Paulo]
- 1992 Cartas de longe          Serra Alta · 3 min [Rita, Lina]
- 2001 A oficina vira escola    Porto Azul · 3 min [Tomás, Paulo]
- 2009 O álbum da mangueira     Bairro das Flores · 3 min * [Rita, Paulo, Lina]
- 2013 Cartas de volta          Bairro das Flores · 3 min [Rita, Lina]
  chapter 1960s (opening): A chegada à cidade
  chapter 1970s (turning): O primeiro emprego > A casa do quintal
  chapter 1980s (echo): O quintal das festas
  chapter 1990s (echo): Cartas de longe
  chapter 2000s (turning): A oficina vira escola > O álbum da mangueira
  chapter 2010s (closing): Cartas de volta
8 stops · span 45 years · 24 minutes to tell · longest gap 9 years · highlights O quintal das festas, A chegada à cidade, O álbum da mangueira
```

## Interfaz

![print](assets/print.png)

## Gráfico generado por el propio código

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

```bash
./bin/ara1316 demo
./bin/ara1316 guide exemplo/arquivo.json
./bin/ara1316 grafico assets/grafico.svg
./bin/ara1316 serve
./bin/ara1316 --version
```

Luego abre http://127.0.0.1:13160 — solo local, sin red externa, sin telemetría, cero dependencias (solo biblioteca estándar).

## API local

- `GET /api/health` → `{"ok":true,"agente":"ara1316","porta":13160}`
- `GET /api/demo` → la ruta de la demo determinista en JSON
- `POST /api/guide` → arma una ruta desde tu archivo `{items:[...]}`

## Pruebas

```bash
go test ./... -count=1
make check
```

Orden de la ruta, capítulos, destacados, validación, API HTTP y los tres diccionarios i18n (mismas claves) y los tres README enlazados.

## Privacidad

Todo se ejecuta en tu máquina. Ningún dato sale de ella; sin cuentas, rastreadores ni llamadas externas. Tus archivos solo se leen cuando los pasas por la línea de comandos o los pegas en la página.

## Límites honestos

Organizador local de narrativa sobre resúmenes que escribes — no lee tus archivos ni inventa hechos sobre tu familia. Preguntas y destacados son sugerencias; verifica fechas y nombres con familiares antes de compartir, sobre todo historias sensibles.

## Licencia

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
