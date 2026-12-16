# ARA 210 · Redes Sociais com Propósito

![Demonstração do ARA 210 em ação](assets/demo.gif)

<img src="assets/logo.svg" alt="Logo do ARA 210" width="96">

**Presença digital consciente e consistente — sem publicar nada por você.**

O ARA 210 lê seus pilares de conteúdo e seu calendário de posts e mede o que
importa: consistência semana a semana, alinhamento ao propósito, equilíbrio
entre pilares, pausas longas e semanas acima do seu próprio limite. No fim,
monta o plano dos próximos 7 dias com descanso explícito. Tudo local e
privado, só em `127.0.0.1:2100`, zero dependências (só a stdlib do Go).
Segredos na entrada (`token=...`, `senha: ...`) são mascarados.

## O que ele faz

- **Anéis de consistência, alinhamento e equilíbrio** (0–100% cada) e nota
  geral da presença.
- **Alertas honestos**: post fora dos pilares, pausa de 10+ dias, semana
  acima do limite que você mesmo definiu, pilar abandonado.
- **Calendário editorial em grade** na página, com cada post colorido pelo pilar.
- **Plano de 7 dias** a partir da data de referência: pilares menos usados
  primeiro, formatos rotativos e dias de descanso nomeados.

## Exemplo (saída real da demo)

```text
$ ./bin/ara210 demo
Presença com propósito — nota 95/100
Objetivo: Vender peças autorais e ensinar cerâmica para iniciantes (perfil fictício)
Posts: 12 (2.4/semana) · consistência 100% · alinhamento 100% · equilíbrio 84%
Maior pausa: 5 dias · semanas acima do limite: 0

Pilares:
  ensino           5
  bastidores       4
  peças            3
...
Plano dos próximos 7 dias:
  2026-12-17 quinta   peças (texto)
  2026-12-18 sexta    descanso
  2026-12-19 sábado   bastidores (foto)
  2026-12-20 domingo  descanso
  2026-12-21 segunda  ensino (vídeo curto)
  2026-12-22 terça    descanso
  2026-12-23 quarta   descanso
```

![Página do ARA 210: azul escuro vidro, grade editorial e anéis](assets/print.png)

![Gráfico de anéis e pilares gerado pelo próprio código](assets/grafico.svg)

## Como rodar

Requer Go 1.22+. Sem dependências externas.

```sh
./bin/ara210 demo                            # calendário fictício analisado
./bin/ara210 analisar exemplo/calendario.json
./bin/ara210 grafico assets/grafico.svg
./bin/ara210 serve                           # http://127.0.0.1:2100
make check                                   # vet + testes + gráfico byte a byte
```

Entrada: `{"objetivo": "...", "pilares": ["..."], "limite_semanal": 3,
"referencia": "2026-12-16", "posts": [{"data": "2026-12-14", "canal": "...",
"pilar": "...", "formato": "...", "legenda": "..."}]}`.

## API local

| Rota | Descrição |
| --- | --- |
| `GET /api/health` | `{"ok":true,"agente":"ara210","porta":2100}` |
| `GET /api/demo` | análise do calendário fictício em JSON |
| `POST /api/analisar` | analisa o JSON enviado no corpo |

## Testes

`go test ./...` — núcleo, plano com limite/descanso, alertas, mascaramento,
determinismo e servidor HTTP (health/demo/POST/página).

## Privacidade

Nenhuma conta é acessada e nada é postado: o ARA 210 só organiza o que você
colar ou apontar num arquivo local. Presença com propósito começa por não
entregar seus dados a ninguém.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
