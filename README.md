# Pollfy — API

Back-end de enquetes compartilháveis por link, sem cadastro, e-mail ou front-end. Go, Chi, PostgreSQL, pgx/pgxpool, SQL explícito e migrations Goose.

## Go e dependências

A primeira verificação foi `go version go1.26.8 linux/amd64`; o repositório não tinha `go.mod` nem código. Após autorização para atualizar, foi instalado **Go 1.27.4**, estável mais recente consultado no [site oficial](https://go.dev/dl/?mode=json), com SHA-256 verificado. Instalação local: `~/sdk/go1.27.4/go`, com atalhos em `~/.local/bin`. O Go anterior do sistema foi preservado.

Para usar a versão instalada na sessão atual:

```bash
export PATH="$HOME/.local/bin:$PATH"
export GOTOOLCHAIN=local
go version
```

`go.mod` e a imagem de build usam **1.27.4**. Chi **v5.5.0**, pgx **v5.13.0** e Goose **v3.30.2** foram resolvidos com `@latest` e fixados no módulo. `GOTOOLCHAIN=local` impede baixar outra toolchain; não há diretiva `toolchain` no módulo.

## Executar com Docker Compose

Requisitos: Docker Engine com Docker Compose v2. Não é necessário instalar Go ou PostgreSQL no host.

```bash
cp .env.example .env
docker compose up --build
```

API: `http://localhost:8080`. O PostgreSQL não publica uma porta no host. O volume `postgres_data` preserva os dados entre reinicializações; `docker compose down` preserva o volume e `docker compose down -v` apaga os dados.

O Compose espera o PostgreSQL ficar saudável. A API aplica as migrations SQL embutidas no binário, com lock de sessão do Goose, antes de abrir o servidor HTTP. Falhas de migration impedem a inicialização. `GET /healthz` verifica a conexão com o banco e responde `200` ou `503`. A API encerra conexões HTTP de forma graciosa ao receber SIGTERM/SIGINT.

```bash
curl -i http://localhost:8080/healthz
```

## Configuração

| Variável | Padrão | Uso |
| --- | --- | --- |
| `DATABASE_URL` | Obrigatória fora do Compose | URL PostgreSQL; o Compose monta a conexão interna com `db:5432`. |
| `HTTP_ADDR` | `:8080` | Endereço de escuta da API; no Compose é fixado em `:8080`. |
| `APP_ENV` | `development` | Aceita `development` ou `production`; produção ativa cookies `Secure` com prefixo `__Host-`. |
| `POSTGRES_PASSWORD` | `pollfy_local` | Senha local usada pelo Compose; altere em ambientes compartilhados. Caracteres reservados de URL precisam ser percent-encoded na `DATABASE_URL`; nesse caso, configure a URL separadamente no Compose. |
| `PORT` | `8080` | Porta publicada no host pelo Compose. |
| `GOTOOLCHAIN` | `local` no Docker | Use também `local` nos comandos Go locais; não baixa outra versão do Go. |
| `TEST_DATABASE_URL` | Ausente | URL PostgreSQL para testes de integração; sem ela, esses testes são explicitamente pulados. |

Em produção, use `APP_ENV=production` atrás de HTTPS. Preserve o cabeçalho `Host` no proxy. As rotas são da mesma origem: POSTs de outra origem são rejeitados e não há CORS habilitado. Requisições sem `Origin`, como `curl`, funcionam normalmente. A API limita corpos JSON a 64 KiB, rejeita campos desconhecidos e retorna erros JSON sem detalhes internos do banco. Respostas têm `Cache-Control: no-store`.

## Contrato

| Método e rota | Sucesso | Descrição |
| --- | --- | --- |
| `POST /api/polls` | `201` | Cria e retorna `id` público e `admin_token`; inclui `Location`. |
| `GET /api/polls/{id}` | `200` | Pergunta, opções ordenadas, configurações, `status`, `has_voted`, `editable` e, quando editável e existente, `previous_vote`. |
| `POST /api/polls/{id}/votes` | `200` | Insere ou atualiza; retorna `id`, `option_id` e `name` somente se identificado. |
| `GET /api/polls/{id}/results` | `200` | `poll_id`, `status`, `total` e `options` com `count`, inclusive zeros; `names` somente no modo identificado. |
| `POST /api/polls/{id}/close` | `204` | Requer Bearer administrativo; idempotente. |
| `GET /healthz` | `200` | Prontidão da API e do banco. |

Criação exige `question` (1–500 caracteres após trim), `type` (`text` ou `schedule`) e `options` (2–10). Configurações opcionais: `anonymous` (padrão `true`), `allow_multiple` (padrão `false`) e `expires_at` (padrão `null`, sem expiração; quando informado, deve estar no futuro).

- `text`: cada opção contém `text` (1–300 caracteres após trim). Duplicatas são rejeitadas com comparação Unicode sem distinção de caixa.
- `schedule`: cada opção contém `starts_at` e, opcionalmente, `ends_at`. Datas exigem RFC 3339 com `Z` ou offset. O fim deve ser posterior ao início. Instantes equivalentes em offsets diferentes são duplicatas; ponto e intervalo com o mesmo início são opções distintas. A precisão é normalizada para microssegundos, compatível com `timestamptz`, e a ordem enviada é preservada. Horários passados são permitidos e não encerram a votação.
- No modo identificado (`anonymous: false`), cada voto exige `name` de 1–100 caracteres após trim, sem caracteres de controle. No anônimo, `name` enviado é descartado e nunca persistido.
- O primeiro GET de uma enquete existente emite cookie aleatório de 256 bits, persistente por um ano, `HttpOnly`, `SameSite=Lax`, `Path=/` e `Secure` em produção. Em desenvolvimento chama-se `pollfy_browser`; em produção, `__Host-pollfy_browser`. O identificador é reutilizado e não usa IP. É preciso consultar a enquete e preservar o cookie antes de votar.
- Em voto único, cada navegador mantém uma linha; reenviar substitui opção/nome. Em respostas repetidas, cada envio cria uma linha, mesmo com o mesmo cookie; `has_voted` continua disponível, mas não há `previous_vote` editável. Reenvios por falhas de rede também contam novamente nesse modo.
- `status` é `open`, `closed` ou `expired`. Enquetes encerradas/expiradas rejeitam inserções e alterações. Antes disso, resultados exigem cookie de quem já votou ou Bearer válido; depois ficam públicos.
- O token administrativo tem 256 bits, é separado do ID público e aparece somente na criação. O banco guarda SHA-256 do token e a comparação é em tempo constante. Guarde a resposta da criação; não há recuperação de token ou conta.
- O controle é por cookie/navegador, não por pessoa: apagar o cookie ou usar outro navegador cria outra identidade.

Erros: `400` entrada inválida/opção de outra enquete/cookie ausente no voto; `401` token administrativo inválido no encerramento; `403` resultados ocultos/origem rejeitada; `404` inexistente; `409` votação encerrada/expirada; `413` corpo grande; `415` Content-Type incorreto; `503` indisponibilidade. Formato:

```json
{"error":{"code":"poll_closed","message":"enquete encerrada ou expirada"}}
```

## Exemplos de curl

Os exemplos usam `curl` e `jq`. Execute na mesma sessão para preservar as variáveis. Compartilhe o ID público; um futuro front-end pode usar esse ID em sua URL. Nunca inclua o token administrativo no link público.

### Criar uma enquete de texto

```bash
BASE=http://localhost:8080
CREATED=$(curl -fsS -X POST "$BASE/api/polls" \
  -H 'Content-Type: application/json' \
  -d '{"question":"Qual opção você prefere?","type":"text","options":[{"text":" ESCOLHO A "},{"text":"ESCOLHO B"}]}')
POLL_ID=$(printf '%s' "$CREATED" | jq -r .id)
ADMIN_TOKEN=$(printf '%s' "$CREATED" | jq -r .admin_token)

# Receber o cookie e descobrir o ID de uma opção.
POLL=$(curl -fsS -c voter.cookies -b voter.cookies "$BASE/api/polls/$POLL_ID")
OPTION_ID=$(printf '%s' "$POLL" | jq -r '.options[0].id')

# Antes do voto, a consulta sem token retorna 403.
curl -i -b voter.cookies "$BASE/api/polls/$POLL_ID/results"

curl -fsS -b voter.cookies -c voter.cookies \
  -H 'Content-Type: application/json' \
  -d "{\"option_id\":\"$OPTION_ID\"}" "$BASE/api/polls/$POLL_ID/votes"

# Agora o mesmo navegador pode consultar resultados.
curl -fsS -b voter.cookies "$BASE/api/polls/$POLL_ID/results" | jq

# Mudar a opção mantém o total em um voto.
OPTION_B=$(printf '%s' "$POLL" | jq -r '.options[1].id')
curl -fsS -b voter.cookies -H 'Content-Type: application/json' \
  -d "{\"option_id\":\"$OPTION_B\"}" "$BASE/api/polls/$POLL_ID/votes"
curl -fsS -b voter.cookies "$BASE/api/polls/$POLL_ID" | jq

# Administrador pode consultar a qualquer momento, sem cookie.
curl -fsS -H "Authorization: Bearer $ADMIN_TOKEN" \
  "$BASE/api/polls/$POLL_ID/results" | jq

# Encerrar (repetir retorna 204 e preserva a data do primeiro encerramento).
curl -i -X POST -H "Authorization: Bearer $ADMIN_TOKEN" \
  "$BASE/api/polls/$POLL_ID/close"

# Resultado agora é público, sem cookie ou token.
curl -fsS "$BASE/api/polls/$POLL_ID/results" | jq
```

### Criar uma enquete de horários, identificada, com respostas repetidas

```bash
SCHEDULE=$(curl -fsS -X POST "$BASE/api/polls" \
  -H 'Content-Type: application/json' \
  -d '{
    "question":"Quando vamos nos reunir?",
    "type":"schedule",
    "anonymous":false,
    "allow_multiple":true,
    "options":[
      {"starts_at":"2027-02-01T15:00:00-03:00","ends_at":"2027-02-01T18:00:00-03:00"},
      {"starts_at":"2027-02-02T18:00:00Z"}
    ]
  }')
SCHEDULE_ID=$(printf '%s' "$SCHEDULE" | jq -r .id)
SCHEDULE_TOKEN=$(printf '%s' "$SCHEDULE" | jq -r .admin_token)
SCHEDULE_POLL=$(curl -fsS -c voter.cookies -b voter.cookies "$BASE/api/polls/$SCHEDULE_ID")
SCHEDULE_OPTION=$(printf '%s' "$SCHEDULE_POLL" | jq -r '.options[0].id')

curl -fsS -b voter.cookies -H 'Content-Type: application/json' \
  -d "{\"option_id\":\"$SCHEDULE_OPTION\",\"name\":\"Ana\"}" \
  "$BASE/api/polls/$SCHEDULE_ID/votes"
curl -fsS -b voter.cookies "$BASE/api/polls/$SCHEDULE_ID/results" | jq
curl -i -X POST -H "Authorization: Bearer $SCHEDULE_TOKEN" \
  "$BASE/api/polls/$SCHEDULE_ID/close"
```

Para definir prazo, acrescente `"expires_at":"2027-01-31T23:59:00-03:00"` à criação, substituindo por uma data futura. O prazo independe dos horários das opções. A expiração é calculada em cada requisição; não requer tarefa agendada.

## Camadas e consistência

```text
cmd/api/                       configuração, migrations, pool, servidor e shutdown
internal/handler/              Chi, JSON, datas RFC 3339, cookies, Bearer e status HTTP
internal/service/              validação, autorização e regras de negócio
internal/domain/               entidades e erros de domínio
internal/repository/postgres/  SQL explícito e transações pgx
migrations/                    SQL versionado e executor Goose com embed
```

O serviço depende de uma interface de repositório. O repositório abre transação e bloqueia a linha da enquete com `SELECT ... FOR UPDATE`; o serviço avalia autorização e estado dentro desse bloqueio. Votos, encerramento e leitura de resultados seguem o mesmo protocolo. O relógio do banco é consultado **depois** de obter o bloqueio, e o INSERT verifica novamente o prazo com `clock_timestamp()`.

O índice único parcial `(poll_id, browser_id) WHERE NOT allow_multiple` e o UPSERT garantem um único voto editável mesmo sob concorrência. A FK composta `(poll_id, option_id)` impede referências a opções de outras enquetes. Outra FK vincula a modalidade do voto à configuração da enquete, e um CHECK impede armazenar nome em voto anônimo. Não há cache de totais: resultados agregam os votos com LEFT JOIN para incluir opções zeradas. A serialização por enquete prioriza consistência; enquetes diferentes não compartilham o bloqueio de linha.

## Executar e testar fora do Docker

Com um PostgreSQL acessível:

```bash
export PATH="$HOME/.local/bin:$PATH"
export GOTOOLCHAIN=local
export DATABASE_URL='postgres://pollfy:pollfy_local@localhost:5432/pollfy?sslmode=disable'
go run ./cmd/api
```

Testes unitários e integração:

```bash
GOTOOLCHAIN=local go test ./...

# O usuário do banco precisa de permissão CREATE SCHEMA.
TEST_DATABASE_URL='postgres://pollfy:pollfy_local@localhost:5432/pollfy?sslmode=disable' \
  GOTOOLCHAIN=local go test -count=1 -v ./...

# Alternativa inteiramente via Compose; inicia o banco e executa a suíte.
docker compose --profile test run --build --rm test
```

Os testes de integração criam um schema exclusivo, reaplicam as migrations para verificar idempotência e removem apenas esse schema ao terminar. Sem `TEST_DATABASE_URL`, `go test ./...` executa os testes unitários e pula a integração; não usa banco em memória nem simula PostgreSQL.

Cobertura funcional: validação de texto e horários; normalização de offsets e precisão; 32 votos simultâneos do mesmo navegador; edição sem aumentar total; respostas repetidas e nomes; FK de opção de outra enquete; expiração após espera pelo lock; fechamento concorrente e idempotente; visibilidade antes/depois de votar e encerrar; zero votos; cookie persistente e seguro em produção; fluxo HTTP completo e erros JSON.

### Verificações executadas nesta entrega

- `go test ./...` passou com Go 1.27.4 e PostgreSQL real 18.6 temporário, incluindo a suíte HTTP e todos os cenários de integração.
- `go test -race -count=1 -timeout=90s ./...` passou com o mesmo PostgreSQL; `go vet ./...` também passou.
- O build da API e as migrations foram executados; nenhuma outra toolchain foi baixada automaticamente.
- Docker não está instalado/disponível no PATH deste ambiente; o fluxo Compose não pôde ser executado aqui. Os arquivos e o serviço `test` estão prontos para essa validação em uma máquina com Docker.
