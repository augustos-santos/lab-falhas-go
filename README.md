# Lab Falhas Go

Um projeto Go propositalmente desenvolvido com bugs e falhas para fins educacionais e de treinamento.

## Descrição do Projeto

**Lab Falhas Go** é uma API REST desenvolvida em Go que implementa um sistema de gerenciamento de usuários e organizações. O projeto utiliza um conjunto de tecnologias modernas e segue uma arquitetura em camadas (handlers → service → repository) para demonstrar padrões de desenvolvimento, mas contém múltiplas falhas intencionais que refletem problemas comuns em aplicações Go em produção.

## Arquitetura

O projeto segue um padrão em camadas:

```
├── cmd/
│   └── api/              # Ponto de entrada da aplicação
├── internal/
│   ├── db/               # Conexão com banco de dados PostgreSQL
│   ├── etcd/             # Cliente e integração com etcd
│   ├── handlers/         # Camada HTTP (recebe requisições)
│   ├── service/          # Lógica de negócio
│   ├── repository/       # Acesso aos dados (persistência)
│   └── model/            # Estruturas de dados
└── docker-compose.yml    # Orquestração de containers
```

## Componentes Principais

### Modelo de Dados
- **Organization**: Representa uma organização com ID e Nome
- **User**: Representa um usuário com ID, Nome e ID da Organização

### Endpoints da API
- `POST /users` - Criar novo usuário
- `POST /orgs` - Criar nova organização

### Dependências Externas
- **PostgreSQL 15**: Banco de dados relacional para persistência
- **etcd v3.5.12**: Armazenamento distribuído de configurações e permissões
- **Go 1.25.4**: Linguagem de programação

## Executando o Projeto

### Pré-requisitos
- Docker e Docker Compose instalados

### Passos para Rodar
```bash
# Clonar o repositório
git clone <url-do-repositorio>
cd lab-falhas-go

# Iniciar os serviços
docker-compose up --build

# A API estará disponível em http://localhost:8080
```

### Parando os Serviços
```bash
docker-compose down
```

## Exemplo de Requisições

### Criar Organização
```bash
curl -X POST http://localhost:8080/orgs \
  -H "Content-Type: application/json" \
  -d '{"id":"org1","name":"Tech Company"}'
```

### Criar Usuário
```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"id":"user1","name":"João Silva","organization_id":"org1"}'
```

## Fluxo de Operação

1. Cliente faz requisição HTTP
2. Handler recebe a requisição e git pdecodifica o JSON
3. Service executa a lógica de negócio (validações, permissões via etcd)
4. Repository persiste os dados no PostgreSQL
5. Resposta HTTP é retornada ao cliente

## Bugs e Falhas Encontrados / Resolvidos

| # | Descrição | Status | Localização | Tipo |
|---|-----------|--------|-------------|------|
| 1 | Descreva o erro | ❌ Não Resolvido | `arquivo:linha` | Tipo do erro |


### Legenda
- ❌ Não Resolvido
- ✅ Resolvido

## Propósito Educacional

Este projeto foi desenvolvido para:
- Demonstrar erros comuns em aplicações Go
- Servir como exercício de identificação e correção de bugs
- Praticar debugging e testes
- Compreender boas práticas de tratamento de erros
- Aprender sobre padrões de arquitetura em Go

---

**Desenvolvido para fins educacionais** | Lab Falhas Go © 2025
