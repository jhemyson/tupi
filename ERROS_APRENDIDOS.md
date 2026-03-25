# Erros Aprendidos

Registro de erros encontrados durante o desenvolvimento para nao repetir.

## Formato

```
### [DATA] - Descricao curta do erro
**Tarefa**: T0X
**O que aconteceu**: descricao do erro
**Por que aconteceu**: causa raiz
**Como corrigiu**: solucao aplicada
**Como evitar no futuro**: regra ou check que previne
```

---

### 2026-03-25 - Storage implementado sem sqlc (queries manuais)
**Tarefa**: T10
**O que aconteceu**: O subagente implementou o repository com queries SQL manuais (database/sql direto) em vez de usar sqlc para gerar codigo type-safe como definido no plano.
**Por que aconteceu**: O subagente optou pelo caminho mais simples (SQL manual) por nao saber se sqlc estava instalado, ignorando a decisao tecnica do plano.
**Como corrigiu**: Gerou codigo sqlc (`sqlc generate`), reescreveu repository.go para usar `*Queries`, `SaveTransactionParams`, e `Transaction` model gerados. Testes continuaram passando.
**Como evitar no futuro**: Instrucao explícita para subagentes: "Verificar se a ferramenta esta instalada antes de decidir nao usa-la. Se esta no plano, e obrigatorio."
