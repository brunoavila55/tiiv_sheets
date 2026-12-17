# AGENTS.md — TIIV Sheets · New Life

Plano mestre e guia para qualquer pessoa (ou agente de IA) que for trabalhar neste repositório.
Leia tudo antes de alterar código.

---

## 1. Objetivo

App **extremamente simples** para a equipe da **New Life** transformar os relatórios do ERP
(planilha "base": aniversariantes ou aniversários de ativação/instalação) no CSV que o
**chatbot oficial da Meta (WhatsApp Business API)** importa para disparar **templates de marketing**.

Fluxo do usuário (3 cliques):

1. Arrasta uma ou várias planilhas (`.xlsx` ou `.csv`).
2. Escolhe **Aniversário** ou **Ativação**.
3. Clica em **Converter** → recebe arquivos já nomeados, prontos para baixar ou editar.

Extras:

- **Editor de CSV** embutido (editar células, adicionar/remover linhas, buscar, validar telefones, salvar, baixar).
- **Histórico** de todas as conversões, com nomes padronizados para não confundir quando houver muitas.

---

## 2. Formatos

### 2.1 Entrada — planilha "base" (exportada do ERP)

Aba única (`Data`). Linha 1 = cabeçalho. Linha 2 pode ser uma linha "resumo" só com Dia/Mês.
Última linha costuma ser `Qtd: N` (rodapé, ignorar).

| Coluna             | Exemplo                                  | Uso                         |
|--------------------|------------------------------------------|-----------------------------|
| Cód Cliente        | 35583                                    | identifica linha válida     |
| Cliente            | ALISSON GONÇALVES                        | → nome em "Dados extras"    |
| CPF/CNPJ           | 024.916.880-42                           | ignorado (dado sensível)    |
| Tipo Cliente       | Física                                   | ignorado                    |
| **Celular**        | 54997064089                              | → **Número de telefone**    |
| Adesão / Ativação  | 19/07/2022                               | → "anos de cliente" (opção) |
| Status Contrato    | Ativo / Suspenso                         | informativo                 |
| Plano, Email, …    |                                          | ignorados                   |
| Fone Residencial   | 5493276452                               | fallback só se for celular  |
| Dia / Mês          | 16 / 12                                  | → **data de referência**    |
| Cidade / Empresa   | Passo Fundo                              | informativo                 |

As colunas são localizadas **pelo nome do cabeçalho** (sem acento, sem caixa), nunca pela posição.
Sinônimos aceitos: `celular|telefone|whatsapp|fone celular`, `cliente|nome`, `dia`, `mes|mês`.

### 2.2 Saída — modelo "model.csv" (Meta / chatbot)

```
Número de telefone;Dados extras\r\n
5554997064089;Alisson\r\n
```

**Aniversário** (template com `{{customer_name}}`) usa 3 colunas — o nome vai em **Parâmetro 1** e "Dados extras" fica vazio:

```
Número de telefone;Dados extras;Parâmetro 1\r\n
5554997064089;;Alisson\r\n
```

**Ativação** continua com 2 colunas (até o template dela ser confirmado).

- Separador `;`, UTF-8 **sem BOM**, quebra de linha `CRLF` — idêntico ao `model.csv` recebido.
- **Número de telefone**: só dígitos, formato E.164 sem `+` → `55` + DDD + número (12 ou 13 dígitos).
- **Dados extras**: valor da variável do template. Padrão = **primeiro nome** em "Título" (`ALISSON GONÇALVES` → `Alisson`).
  Opções na tela: primeiro nome · nome completo · anos de cliente (útil em Ativação) · vazio.

---

## 3. Regras de conversão (backend, `internal/convert`)

1. Ler `.xlsx` (excelize) ou `.csv` (detecta `;` ou `,`, aceita BOM/Latin-1→UTF-8).
2. Encontrar a linha de cabeçalho (primeira linha que contém a coluna de celular).
3. Para cada linha seguinte:
   - Ignorar linha vazia, linha sem nome e sem telefone, rodapé `Qtd:`.
   - Telefone = dígitos de `Celular`; se vazio/inválido, tenta `Fone Residencial` **apenas se** parecer celular.
   - Normalização: remove zeros à esquerda; 10–11 dígitos → prefixa `55`; 12–13 começando com `55` → mantém.
     Celular com 10 dígitos (sem o 9) ganha o `9` após o DDD quando o primeiro dígito do número é 6–9.
   - Inválido → vai para a lista de **ignorados** com o motivo (mostrada na tela).
   - **Duplicado** (mesmo telefone, ex.: cliente com 2 contratos) → mantém o primeiro, registra como ignorado.
   - Nome: remove parênteses `(PONTO 2)`, números soltos, aspas e espaços duplos; capitaliza respeitando `da/de/do/dos/e`.
4. Data de referência: `Dia`/`Mês` da planilha + ano atual (fuso America/Sao_Paulo); se ausente, data de hoje.
   O usuário pode sobrescrever na tela.

### 3.1 Nome dos arquivos gerados

```
NewLife_<Tipo>_<DD-MM-AAAA>[_<n>].csv
NewLife_Aniversario_16-12-2026.csv
NewLife_Ativacao_16-12-2026.csv
NewLife_Aniversario_16-12-2026_2.csv   ← segunda conversão do mesmo tipo e data
```

- Sem acentos/espaços (seguro para qualquer sistema e para upload na Meta).
- Sufixo `_n` garante unicidade (índice único no banco).
- O usuário pode renomear pelo histórico/editor (o nome continua sendo sanitizado e único).

---

## 4. Arquitetura

```
┌──────────┐  HTTPS  ┌────────┐  HTTP  ┌───────────────────────────┐  SQL  ┌────────────┐
│ Navegador│ ──────▶ │ Caddy  │ ─────▶ │ app (Go)                   │ ────▶ │ PostgreSQL │
│ React SPA│         │ TLS LE │        │  /api/*  + SPA estático    │       │   16       │
└──────────┘         └────────┘        └───────────────────────────┘       └────────────┘
```

- **Um único binário Go** serve a API (`/api/...`) e os arquivos estáticos do React (build embutido via `embed`).
- **Caddy** faz HTTPS automático (Let's Encrypt) para `newlife.tiiv.com.br`.
- Tudo em **Docker Compose** (`deploy/docker-compose.yml`).

### 4.1 Estrutura de pastas

```
.
├── AGENTS.md                 ← este arquivo
├── README.md
├── backend/
│   ├── cmd/server/main.go    ← bootstrap HTTP, migrations, embed do frontend
│   ├── internal/
│   │   ├── convert/          ← parsing da base + geração do CSV (puro, testado)
│   │   ├── naming/           ← regras de nome de arquivo
│   │   ├── store/            ← PostgreSQL (pgx) + migrations SQL
│   │   ├── auth/             ← login por senha única + cookie assinado (HMAC)
│   │   └── api/              ← handlers HTTP
│   └── web/                  ← pacote Go que embute web/dist (build do frontend, gerado no Docker)
├── frontend/                 ← React + Vite + TypeScript
│   └── src/
│       ├── pages/            ← Converter, Historico, Editor, Login
│       ├── components/       ← UI (PageTitle/Panel), DropZone, Modal, Toast
│       ├── api.ts            ← cliente HTTP
│       └── index.css         ← tema (tokens de cor, layout, componentes)
├── deploy/
│   ├── docker-compose.yml    ← db + app (+ caddy no perfil "caddy")
│   ├── Caddyfile
│   ├── deploy.sh             ← cria .env com senhas aleatórias e sobe tudo
│   ├── nginx-newlife.conf    ← alternativa se o servidor já usa Nginx
│   └── .env.example
└── Dockerfile                ← multi-stage: node build → go build → imagem final
```

### 4.2 Banco de dados

```sql
CREATE TABLE conversions (
  id             BIGSERIAL PRIMARY KEY,
  kind           TEXT NOT NULL CHECK (kind IN ('aniversario','ativacao','avulso')),
  file_name      TEXT NOT NULL UNIQUE,
  source_name    TEXT NOT NULL,          -- nome do arquivo original enviado
  reference_date DATE NOT NULL,
  extra_field    TEXT NOT NULL,          -- primeiro_nome | nome_completo | anos_cliente | vazio
  row_count      INT  NOT NULL,
  skipped        JSONB NOT NULL DEFAULT '[]',  -- [{linha, nome, motivo}]
  csv_content    TEXT NOT NULL,
  created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);
```

Migrations versionadas em `backend/internal/store/migrations/*.sql`, aplicadas no boot (tabela `schema_migrations`).
**Não** guardamos a planilha original (minimiza dados pessoais: CPF, e-mail etc. nunca vão para o banco).

### 4.3 API

| Método | Rota                                  | Descrição                                              |
|--------|---------------------------------------|--------------------------------------------------------|
| POST   | `/api/login`                          | `{password}` → cookie `tiiv_session` (HttpOnly, 7 dias) |
| POST   | `/api/logout`                         |                                                        |
| GET    | `/api/me`                             | 200 se logado, 401 se não                              |
| POST   | `/api/convert`                        | multipart: `files[]`, `kind`, `extra`, `date?` → lista de conversões criadas |
| GET    | `/api/conversions?q=&kind=`           | histórico (sem o conteúdo)                             |
| GET    | `/api/conversions/{id}`               | metadados + linhas (para o editor)                     |
| PUT    | `/api/conversions/{id}`               | `{file_name?, rows?}` salva edição                     |
| DELETE | `/api/conversions/{id}`               | remove                                                 |
| GET    | `/api/conversions/{id}/download`      | CSV com `Content-Disposition` = nome padronizado       |
| GET    | `/api/conversions/zip?ids=1,2,3`      | vários CSVs num `.zip` (`NewLife_Lote_<data>_<hora>.zip`) |
| POST   | `/api/conversions/import`             | importa um CSV avulso para editar (`kind=avulso`)       |
| GET    | `/healthz`                            | liveness                                               |

Limites: 20 MB por upload, 20 arquivos por envio.

### 4.4 Autenticação

O app fica na internet e manipula nomes e telefones de clientes → **exige senha**.
Senha única definida em `APP_PASSWORD` (env). Sessão = token HMAC-SHA256 (`SESSION_SECRET`) com expiração.
Simples de propósito: sem cadastro de usuários.

---

## 5. Interface — moderna, cores e logo New Life

> Primeira versão foi Art Déco; o usuário pediu **visual moderno** mantendo cores e logo.

- **Cor primária**: `#0A24DB` (azul New Life), variações `#081CB3` (hover) e `#061585` (gradiente),
  tons claros `#EEF1FF`/`#DDE3FF` para seleção. Fundo `#F4F6FB`, cartões brancos com borda `#E4E8F2`,
  cantos arredondados (14px) e sombras suaves.
- **Tipografia**: `Inter` (variable, self-hosted via `@fontsource-variable/inter`).
- **Ícones**: `lucide-react`.
- **Layout**: barra lateral azul em gradiente com a logo branca (`frontend/public/logo-newlife.webp`) e navegação;
  no celular vira barra superior com menu. Login em tela dividida (painel azul com logo + formulário).
- Responsivo, foco visível, contraste AA.

### Telas

1. **Login** — cartão central com logo e campo de senha.
2. **Converter** — dropzone, seletor "Aniversário | Ativação" (cartões com ícone e radio), opção "Dados extras",
   data de referência (auto), botão Converter. Resultado: cartões por arquivo com nome, nº de contatos, ignorados
   (expansível com motivo), botões **Baixar** e **Editar**, e "Baixar todos".
3. **Histórico** — tabela com busca e filtro por tipo; ações baixar/editar/renomear/excluir.
4. **Editor de CSV** — grade editável (células `contenteditable`/inputs), adicionar/remover linha, buscar,
   destaque de telefones inválidos, renomear, salvar, baixar. Pode abrir uma conversão ou importar um CSV qualquer.

---

## 6. Desenvolvimento

```bash
# banco local
docker run -d --name tiiv-pg -e POSTGRES_PASSWORD=dev -e POSTGRES_DB=tiiv -p 5432:5432 postgres:16-alpine

# backend
cd backend
DATABASE_URL=postgres://postgres:dev@localhost:5432/tiiv?sslmode=disable APP_PASSWORD=dev SESSION_SECRET=dev go run ./cmd/server

# frontend (proxy /api → :8080)
cd frontend && npm install && npm run dev
```

Testes: `cd backend && go test ./...` (o pacote `convert` tem testes com a planilha de exemplo).

### Variáveis de ambiente

| Variável         | Obrigatória | Descrição                                  |
|------------------|-------------|--------------------------------------------|
| `DATABASE_URL`   | sim         | string de conexão PostgreSQL               |
| `APP_PASSWORD`   | sim         | senha de acesso ao app                     |
| `SESSION_SECRET` | sim         | segredo HMAC das sessões (32+ caracteres)  |
| `PORT`           | não         | padrão `8080`                              |
| `COOKIE_SECURE`  | não         | `true` em produção                          |

---

## 7. Deploy (servidor `177.72.80.11`, domínio `newlife.tiiv.com.br`)

1. DNS: registro **A** `newlife.tiiv.com.br → 177.72.80.11`.
2. No servidor (Docker + Compose instalados):
   ```bash
   git clone https://github.com/brunoavila55/tiiv_sheets /opt/tiiv_sheets
   bash /opt/tiiv_sheets/deploy/deploy.sh   # 1ª vez: cria deploy/.env e mostra a senha do app
   ```
3. Se as portas 80/443 estiverem livres, o script sobe o **Caddy** (perfil `caddy`), que emite o certificado sozinho.
   Se já houver Nginx nelas, o script sobe só db + app em `127.0.0.1:8080`; use `deploy/nginx-newlife.conf` + `certbot --nginx`.
4. Atualizar: `bash /opt/tiiv_sheets/deploy/deploy.sh` (faz `git pull` e rebuild).

> **Servidor atual (177.72.80.11):** as portas 80/443 são do **Traefik** já existente. A rota de
> `newlife.tiiv.com.br` (com certificado Let's Encrypt) está em `/opt/tiiv_sheets/deploy/docker-compose.override.yml`,
> que existe **só no servidor**. Não apague esse arquivo, senão o site sai do ar no próximo deploy.
5. Backup: `docker compose exec db pg_dump -U tiiv tiiv > backup.sql`.

---

## 8. Convenções

- Código e identificadores em inglês; textos da interface e documentação em português.
- Go: `gofmt`, sem frameworks pesados (stdlib `net/http` com roteamento do Go 1.22+, `pgx`, `excelize`).
- React: componentes funcionais + hooks, TypeScript estrito, sem biblioteca de UI (CSS próprio + ícones lucide).
- Nunca registrar em log nomes/telefones de clientes.
- Qualquer mudança no formato de saída deve manter compatibilidade exata com `model.csv` (teste em `convert`).

## 9. Roadmap (fora do escopo inicial)

- Usuários individuais e auditoria.
- Envio direto para a API da Meta / plataforma de chatbot.
- Agendamento diário automático a partir do ERP.
