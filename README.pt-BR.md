![demo](assets/demo.gif)

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

# ![logo](assets/logo.svg) ARA 1316 · Guia de Arquivos Pessoais

> Um álbum narrado que transforma itens do arquivo pessoal em roteiro de histórias — capítulos por década, destaques, pessoas recorrentes e perguntas para contar bem.

Interface em inglês (padrão), português e espanhol — use o seletor EN/PT/ES; a preferência fica salva no localStorage.

## O que faz

O Guia de Arquivos Pessoais ("conta histórias e roteiros de arquivos pessoais") ordena itens do arquivo em roteiro cronológico, agrupa em capítulos por década com perguntas narrativas, estima o tempo de contação e destaca destaques e pessoas, lugares e temas recorrentes.

- Roteiro cronológico de histórias com intervalos em anos entre paradas
- Capítulos por década com perguntas narrativas (abertura, virada, eco, fechamento)
- Estimativa de tempo de contação e destaques pelo peso emocional
- Pessoas/lugares/temas recorrentes; interface álbum narrado trilíngue (EN padrão / PT / ES), azul céu

## Demo determinística (offline, dados fictícios, data de referência 2026-12-17)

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

## Interface

![print](assets/print.png)

## Gráfico gerado pelo próprio código

![grafico](assets/grafico.svg)

## Como rodar

```bash
./bin/ara1316 demo
./bin/ara1316 guide exemplo/arquivo.json
./bin/ara1316 grafico assets/grafico.svg
./bin/ara1316 serve
./bin/ara1316 --version
```

Depois abra http://127.0.0.1:13160 — só local, sem rede externa, sem telemetria, zero dependências (só biblioteca padrão).

## API local

- `GET /api/health` → `{"ok":true,"agente":"ara1316","porta":13160}`
- `GET /api/demo` → o roteiro da demo determinística em JSON
- `POST /api/guide` → monta um roteiro do seu arquivo `{items:[...]}`

## Testes

```bash
go test ./... -count=1
make check
```

Ordenação do roteiro, capítulos, destaques, validação, API HTTP e os três dicionários i18n (mesmas chaves) e os três READMEs linkados.

## Privacidade

Tudo roda na sua máquina. Nenhum dado sai dela; sem contas, rastreadores ou chamadas externas. Seus arquivos só são lidos quando você os passa na linha de comando ou cola na página.

## Limites honestos

Organizador local de narrativa sobre resumos que você escreve — não lê seus arquivos nem inventa fatos sobre sua família. Perguntas e destaques são sugestões; confira datas e nomes com parentes antes de compartilhar, sobretudo histórias sensíveis.

## Licença

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
