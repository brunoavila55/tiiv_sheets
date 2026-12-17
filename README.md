# TIIV Sheets · New Life

Converte os relatórios de **aniversariantes** e **ativações** do ERP no CSV do chatbot oficial da Meta
(`Número de telefone;Dados extras`), com histórico, nomes de arquivo padronizados e editor de CSV.

- **Stack:** React + Vite (frontend) · Go (API + arquivos estáticos) · PostgreSQL
- **Plano completo, regras de conversão e arquitetura:** [AGENTS.md](AGENTS.md)

## Rodar em produção

```bash
git clone https://github.com/brunoavila55/tiiv_sheets /opt/tiiv_sheets
bash /opt/tiiv_sheets/deploy/deploy.sh
```

## Desenvolvimento

Veja a seção 6 do [AGENTS.md](AGENTS.md).
