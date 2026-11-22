# Histórico do projeto

Registro compartilhado entre Codex e Claude: leia antes de começar e acrescente uma entrada no final ao terminar cada tarefa (regras no AGENTS.md).

## Histórico inicial (reconstruído em 2026-10-19)

Fonte: conversas do Codex com cwd nesta pasta (banco `state_5.sqlite` / `thread_history_1.sqlite`) e `git log`. Antes de 2026-05-22 o repositório só tem commits do upstream (Evolution Foundation, até a v0.7.1 de 2026-05-06).

### 2026-05-22 — Codex — Integração Chatwoot por instância no manager
- Implementada a integração Chatwoot por instância (cada instância com sua caixa de entrada) e um botão com o ícone do Chatwoot ao lado do balão azul na lista de instâncias, abrindo modal de configuração.
- Fork publicado em github.com/allen-xavier/evolution-go e imagem enviada ao GHCR para uso em stack Docker Swarm.
- Vários ajustes para o botão aparecer sem Ctrl+F5 e para o modal abrir; correções de sincronização de mensagens (contatos duplicados, 422, source_id único, fallback PN/LID, erro 463 no envio).
- Pendências: na época, respostas do Chatwoot não chegavam ao WhatsApp em instâncias novas.

### 2026-05-23/24 — Codex — Restauração do core e integração segura
- O usuário reclamou que as mudanças mexeram no envio de WhatsApp do Evolution e quebraram até o envio normal; o core foi restaurado ao comportamento upstream.
- Integração Chatwoot refeita "segura", sem alterar o funcionamento do Evolution; correções para contatos LID → telefone, recriação de binding quando a conversa some, variações no payload de criação de contato.
- Decisão: alterações ficam só na integração Chatwoot, não na base do Evolution Go.

### 2026-05-28 — Codex — Toggle de injeção (Canal/Tracking)
- Pedido de toggles em "Canal" e "Tracking" no admin para injetar só os ativos no site. Não implementado: o checkout só tem o manager compilado (`manager/dist`) e não há essas telas aqui (provavelmente era de outro projeto).

### 2026-07-23 a 07-28 — Codex — Queda das instâncias, proxy, patches e conector separado (v0.2.0–v0.2.6)
- Diagnóstico da queda de 3 instâncias com proxy pago (mesmo login de proxy para várias instâncias / risco de vazamento do IP do servidor).
- Decisão importante: qualquer mudança no código do Evolution vira patch em `customizations/patches/` (reaplicável a cada release, testada com `Test-EvolutionPatches.ps1`). Patches criados: proxy fail-closed (`PROXY_REQUIRED=true`), reconexão controlada, detalhes de erro de webhook, outbox AMQP durável no PostgreSQL, recuperação de cliente/QR travado, status de instância somente leitura, ciclo de vida de cliente, versão do cliente WhatsApp.
- Decisão: monitor de colisão de proxy só alerta por padrão; quarentena só com `PROXY_COLLISION_ACTION=quarantine` (instância não pode cair do atendimento por IP momentâneo).
- Conector Chatwoot (`integrations/chatwoot-connector`) com tela de proxy/verificação por instância, fila RabbitMQ, stacks Swarm (application/infrastructure); correções de mensagens duplicadas, "[message]" no Chatwoot, instância "conectada" que não recebia mensagens, contato LID criado antes do telefone, `phone_number` nulo chegando ao n8n.
- Rotina: a cada correção, gerar e publicar a imagem no GHCR; o usuário atualiza manualmente no Portainer.

### 2026-08-12 a 09-16 — git — Versões v0.2.7 a v0.3.1
- Commits do usuário: marcação de resposta (v0.2.8), nunca usar PushName de mensagens fromMe como nome do contato, atualização de memória da stack (v0.2.9), watchdog (v0.3.0), correção de instabilidades (v0.3.1).

### 2026-09-16 — Codex — Número sem o 9 e reações virando "[message]"
- Mensagens enviadas pelo Chatwoot não eram entregues para contatos que chegaram com dois números diferentes (com/sem o 9). Correção aplicada só para números brasileiros (prefixo 55), sem afetar estrangeiros; patch `009-preserve-explicit-recipient-jid`. Sistema em produção, mudança feita com cuidado.
- Reações/emojis em mensagens chegavam como "[message]" no Chatwoot e o n8n respondia errado: conector passou a ignorar reações (recebida, removida, criptografada, enviada pela própria conta); publicada a imagem do conector 0.6.3.
- Pendências: a alteração das reações (`integrations/chatwoot-connector/internal/service/service.go` e `service_test.go`) está no working tree sem commit em 2026-10-19.

### 2026-10-20 — Claude — Conector vincula conversa iniciada no Chatwoot (0.6.4)
- O que foi feito: no conector (`integrations/chatwoot-connector`), quando o Chatwoot manda uma mensagem de saída de uma conversa sem vínculo naquela instância (conversa criada direto no Chatwoot pelo agente ou pelo XavierChat ao trocar o número), depois do envio bem-sucedido o conector grava o vínculo contato ↔ conversa (ou aponta o vínculo existente do contato para essa conversa). Antes, a resposta do cliente não achava a conversa e o conector criava outra na mesma caixa. Envio com falha não grava vínculo. 3 testes novos; `go test ./...` passando (rodado em Docker, golang:1.25). Commits `9736b1a` (alteração das reações que estava sem commit, já publicada na 0.6.3) e `d1eab5e`. Imagem `ghcr.io/allen-xavier/evolution-go-chatwoot-connector:0.6.4` (amd64) publicada manualmente.
- Decisões tomadas: nada no core do Evolution nem nos patches. Não foi feito push no `main` do fork, porque o workflow publicaria a tag `latest` do conector; a imagem foi gerada e publicada com tag de versão.
- Pendências: usuário trocar o conector para 0.6.4 no Portainer; push dos commits quando quiser (lembrando que dispara a `latest`).

### 2026-10-20 — Claude — Conector confere se um número tem WhatsApp (0.6.5)
- O que foi feito: rota `POST /chatwoot/check/:instanceId` no conector (protegida pela chave de admin), body `{"numbers": [...]}` (1 a 10). O conector busca o token da instância com a chave global (`/instance/info`) e chama o `/user/check` do Evolution com `formatJid: true` (tenta o número formatado e, se não achar, o original — cobre celular brasileiro com e sem o 9). Responde `query`, `onWhatsapp`, `jid`, `remoteJid`, `verifiedName`; se o Evolution devolver `data: null` (instância sem conexão), responde 502. Usado pelo botão "+" do XavierChat (iniciar conversa digitando um número). 3 testes novos; `go test ./...` passando (Docker, golang:1.25). Commit `6d7869e`. Imagem `ghcr.io/allen-xavier/evolution-go-chatwoot-connector:0.6.5` (amd64) publicada.
- Decisões tomadas: nada no core do Evolution nem nos patches. Sem push no `main` do fork (dispara a `latest`), como na 0.6.4.
- Pendências: usuário trocar o conector para 0.6.5 no Portainer (inclui a 0.6.4).
- Atualização: a pedido do usuário, push dos commits `9736b1a`, `d1eab5e` e `6d7869e` só para o fork dele (`allen/main`); nada no `origin` (Evolution original). Regra registrada no AGENTS.md. O push no `main` dispara os workflows do fork (conector `latest` com o mesmo código da 0.6.5).

### 2026-10-22 — Claude — Vistos do WhatsApp no Chatwoot (conector 0.6.6)
- O que foi feito: os vistos (✓/✓✓/lido) do Chatwoot não batiam com o WhatsApp porque o conector só consumia as filas `message` e `sendmessage` e ignorava os recibos. Agora consome também `receipt` (evento "Receipt", `state` Delivered/Read; ReadSelf e grupos ignorados) e atualiza o status da mensagem no Chatwoot com `PATCH /api/v1/accounts/:account/conversations/:conversation/messages/:id` (só canal API; delivered e read, nunca volta de read para delivered; resposta 4xx do Chatwoot não é repetida). Nova tabela `chatwoot_message_receipts` (AutoMigrate) liga o ID que o conector dá à mensagem no WhatsApp (`chatwootOutboundMessageID`) à conversa/mensagem do Chatwoot; gravada antes do envio (o recibo de entrega pode chegar antes de o envio retornar) e limpa após 30 dias (a cada 6 h). Exemplos de stack com `AMQP_GLOBAL_EVENTS: "MESSAGE,SEND_MESSAGE,READ_RECEIPT"`. 5 testes novos; `go vet` e `go test ./...` ok (Docker, golang:1.25). Commit `00dd535`, push só no `allen`. Imagem `ghcr.io/allen-xavier/evolution-go-chatwoot-connector:0.6.6`. Nada no core do Evolution.
- Decisões tomadas: a fila `receipt` é declarada com os mesmos argumentos da Evolution (quorum), então o conector funciona mesmo antes de a Evolution publicar nela. A tela de eventos de webhook da instância não influencia as filas globais (só `AMQP_GLOBAL_EVENTS`). Mensagens enviadas direto pelo celular do número não são rastreadas.
- Pendências: usuário trocar o conector para 0.6.6 e acrescentar `READ_RECEIPT` em `AMQP_GLOBAL_EVENTS` do serviço da Evolution no Portainer.
- Atualização (0.6.7): em produção o azul (lida) funcionou, mas com o celular do contato em modo avião a mensagem ficou ✓✓. Os recibos dos próprios aparelhos do número (`IsFromMe`, ex.: o celular do número confirmando a cópia que recebeu) não eram filtrados; agora são ignorados (a doc do whatsmeow diz que os próprios aparelhos usam o tipo "sender", mas não é garantido). Cada recibo aplicado vai para o log com o aparelho de origem (`Sender`: `:0` = celular do contato, `:N` = WhatsApp Web/Desktop/tablet vinculado, que o próprio WhatsApp também conta como entregue). Teste novo; `go test ./...` ok. Commit `e81a44f` (push só no `allen`). Imagem `evolution-go-chatwoot-connector:0.6.7`.
- Pendências: usuário trocar para 0.6.7 e repetir o teste do modo avião; se ainda der ✓✓, ver no log do conector a linha "WhatsApp delivered receipt from …" (se o aparelho for `:N`, é o WhatsApp Web/Desktop do contato online).
- Atualização (0.6.8): com 0.6.7 ainda deu ✓✓; o log mostrou o recibo vindo de `28462999949545:38@lid` (aparelho vinculado 38 do contato, não o celular). Decisão (o usuário quer saber se chegou ao celular do contato, para notar celular desligado ou bloqueio): recibo de entrega só conta do aparelho `:0`; leitura conta de qualquer aparelho. Diferente do WhatsApp, que mostra ✓✓ quando chega a qualquer aparelho. Commit no `allen`; imagem `evolution-go-chatwoot-connector:0.6.8`.
- Atualização: o usuário confirmou que o contato do teste estava com o WhatsApp Web aberto (o ✓✓ estava certo) e pediu para manter como o WhatsApp. Revertido (`e952d50`, push no `allen`): o código voltou a ser igual ao da 0.6.7 (entregue de qualquer aparelho do contato; recibos dos próprios aparelhos do número continuam ignorados). Imagem certa: **0.6.7**; a 0.6.8 não deve ser usada.
- Pendências: usuário manter/voltar o conector na 0.6.7 e testar com um celular sem WhatsApp Web em modo avião (deve ficar com um visto).

### 2026-10-21 — Claude — Conector não insiste em número desconectado (0.6.6)
- O que foi feito: no conector (`integrations/chatwoot-connector`), antes de enviar uma resposta do Chatwoot o conector confere o `connected` que já vem no `/instance/info` (consulta que não acorda a instância). Número desconectado: não chama `/send/*` (antes, cada envio fazia o Evolution reiniciar a instância deslogada e entrar no ciclo de QR code, ~700 ciclos/dia por instância e ~3.200 envios/dia de reenvio) e a mensagem espera, conferindo a cada 1 minuto. Notas privadas (só atendentes veem) na conversa: "⏳ ainda não chegou" se o número seguir fora por mais de 2 minutos, "✅ entregue" quando volta, "❌ não entregue" se passar de 1 hora (a mensagem é descartada) ou se o número do cliente não tiver WhatsApp. Coluna nova `agent_notified_at` em `chatwoot_outbound_jobs` (AutoMigrate, nula). 4 testes novos; `go test ./...` passando (Docker, golang:1.25). Imagem `ghcr.io/allen-xavier/evolution-go-chatwoot-connector:0.6.6` (amd64) publicada só com essa tag.
- Decisões tomadas: pedido e aprovação do usuário; nada no core do Evolution nem nos patches; janela de entrega de 1 hora; quedas curtas (menos de 2 minutos) não geram nota. Commit local, sem push (push no `main` dispara a `latest`).
- Pendências: usuário trocar o conector de 0.6.5 para 0.6.6 no Portainer e testar. Ao subir, as respostas presas com mais de 1 hora (≈14, de Michele5, Michele11 e Michele4) são descartadas, cada uma com nota "❌" na conversa. Depois disso, ajustar o alerta "Respostas do Chatwoot não entregues" no Grafana (ops-portainer) para olhar as falhas definitivas.
- Atualização: usuário subiu a 0.6.6. Verificado em produção: as 6 respostas presas com mais de 1 hora (3 da Michele4, 3 da Michele7) foram descartadas e as 6 notas "❌ Resposta NÃO entregue" apareceram nas conversas do Chatwoot; envios normais funcionando; coluna `agent_notified_at` criada. O ciclo de QR da Michele5 e da Michele7 parou. A Michele11 continua gerando QR a cada 5 minutos, mas por causa da reconexão automática do próprio Evolution (`Running reconnect attempt 615`, patch de reconexão), não do conector. Alerta do Grafana "Respostas do Chatwoot não entregues" passou a avisar só das descartadas.
- Pendências: ler o QR ou remover a Michele11 (e a Michele5/Michele7); se quiser, patch para a reconexão automática desistir de instâncias sem credenciais (deslogadas).

### 2026-10-21 — Claude — Patch 010: reconexão automática não gera QR sem credenciais
- O que foi feito: `customizations/patches/010-stop-reconnect-without-credentials.patch`. O agendador de reconexão do patch 002 (`ScheduleReconnect`) tentava para sempre: a Michele11 chegou a `reconnect attempt 615`, cada tentativa com 5 QR codes. Agora, antes de cada tentativa, confere se as credenciais do aparelho existem em `whatsmeow_device`; sem credenciais (deslogado/bloqueado), para, grava `Logged out: waiting for a new QR code scan` e aguarda o QR pelo manager. Nada é removido. Conferido no banco real: as 11 instâncias conectadas têm credenciais; só Michele11 e Michele7 (deslogadas) não. Patches 001–010 aplicados em ordem numa cópia limpa, `go build ./...` e `go test ./pkg/...` passando (2 testes novos). Imagem `ghcr.io/allen-xavier/evolution-go:proxy-safety-v10-20261021` (amd64) publicada só com essa tag; produção continua em `proxy-safety-v9-20260916`. README dos patches atualizado. Commit local `e7468ae` (sem push).
- n8n (mesmo pedido): Retry on Fail (3 tentativas, 5 s) nos 33 nós de aviso Pushcut e `webhook/add`/`remove` do site no "Manter Estancias Evolution" e em 12 avisos Pushcut + download de anexo (HTTP Request34) no "Cartomancia Final Agendamento"; Postgres2 (upsert em `usuarios` por `numero_whats`) passa a continuar o fluxo quando o contato chega sem `phone_number`. Diferença conferida antes de publicar (só essas mudanças); publicado; execuções seguintes todas com sucesso.
- Decisões tomadas: mudança no Evolution só como patch (regra do usuário); nunca remover instâncias (configurações de Chatwoot, proxy e n8n); continua uma rodada de QR por instância deslogada quando o Evolution reinicia (inicialização), e a partida "sob demanda" nos envios (`No client found, attempting to start new instance`) não foi alterada — o conector 0.6.6 já não envia por número desconectado.
- Pendências: usuário trocar o Evolution para `proxy-safety-v10-20261021` no Portainer e testar; push dos commits `8c01330` e `e7468ae` quando quiser.
- Atualização: usuário subiu `proxy-safety-v10-20261021` (16:24 UTC). Verificado: as 11 instâncias com credenciais reconectaram, nenhum ERROR no log; Michele11 e Michele7 (deslogadas) sem nenhum QR e nenhuma tentativa de reconexão (a inicialização não as inicia e não há agendador ativo para elas). Mensagens recebidas durante o reinício chegaram depois (OfflineSyncPreview). No conector 0.6.6, 2 respostas encontraram o número desconectado durante o reinício, esperaram e foram entregues ao reconectar (sem nota, menos de 2 minutos); fila vazia, nada descartado. O caminho novo do patch 010 (parar o agendador sem credenciais) ainda não foi acionado em produção; entra em ação na próxima queda sem credenciais.
- Pendências: ler o QR da Michele11 e da Michele7 quando o WhatsApp liberar; push dos commits quando quiser.
- Correção (n8n, 21/10): o "continuar em erro" do Postgres2 no "Cartomancia Final Agendamento" criou um laço — o item de erro seguia para o HTTP Request2 (OpenAI threads), que manda itens com erro para a saída de erro (Wait8 → HTTP Request2), e 3 execuções (890763, 890782, 890806) rodaram 359 vezes por 1 hora até o timeout. Revertido o Postgres2 para parar a execução (como era antes) e publicado; a diferença publicada era só essa (a versão ativa já tinha o nó novo If26 publicado pelo usuário). Os Retry on Fail continuam.
- n8n (21/10): webhook "Webhook - Confirmação DIVIPAY" passou a responder 200 sem corpo (responseData noData) — antes respondia 500 "No item to return was found" quando o fluxo terminava sem dados e a DiviPay reenviava. Verificado: 5 avisos seguidos com 200, incluindo um pagamento real às 16:52 (execução 891265: pagamento confirmado, mensagem ao cliente, banco e aviso Pushcut). PixGo, R2Gate e SuitPay receberam a mesma correção em seguida (publicado só com essas 3 mudanças; a versão ativa do usuário foi preservada).

### 2026-10-23 — Claude — Patch 011: nova tentativa no download de mídia recebida
- O que foi feito: um comprovante em PDF (cliente +5511965076034, instância b0e4e179) chegou ao Chatwoot só com o nome do arquivo. Pelo Loki: o download no servidor de mídia do WhatsApp falhou com `NO_HOST_CONNECTION` (resposta do proxy da instância) nas 5 tentativas do whatsmeow (~25 s) e o Evolution seguiu sem o arquivo (`media=false` no conector). A imagem enviada 11 minutos depois baixou em 1 s. `customizations/patches/011-retry-media-download.patch`: depois das tentativas do whatsmeow, só para erro de rede (não para 403/404/410, hmac/hash inválido, cancelamento), espera 5 s e tenta de novo, depois 15 s e uma última vez; vale para imagem, áudio, documento e vídeo (inclusive mídia associada), não para figurinha. Arquivo novo `pkg/whatsmeow/service/media_download_retry.go` + testes. Patches 001–011 aplicados em ordem numa cópia limpa (worktree `evo-patch-011`), `go build ./...` e `go test -vet=off ./pkg/...` ok (Docker golang:1.25; o `go vet` acusa código inalcançável pré-existente em whatsmeow.go:983). Imagem `ghcr.io/allen-xavier/evolution-go:proxy-safety-v11-20261023` (amd64). README dos patches atualizado.
- Decisões tomadas: pedido e aprovação do usuário; mudança no core só como patch; o proxy não é contornado no download (segurança do número). Na última semana foi a única falha de rede desse tipo (as outras eram "invalid media hmac" de outra instância). Enquanto espera, as próximas mensagens da mesma instância aguardam (pior caso ~1,5 min a mais, só com rede falhando). No n8n, o "Cartomancia Final Agendamento" ganhou uma proteção: texto que é só nome de arquivo (.pdf/.jpg/...) sem anexo responde pedindo para reenviar ou mandar print.
- Pendências: usuário trocar o Evolution de `proxy-safety-v10-20261021` para `proxy-safety-v11-20261023` no Portainer (v10 continua para voltar atrás); patch e README sem commit.

### 2026-10-24 — Claude — Conector 0.6.9: vídeo que não é MP4 e mídia grande
- O que foi feito: envio de vídeo pelo Chatwoot às vezes terminava em "falhou por mais de 1 hora e foi descartada". Causas: (1) o Evolution só aceita vídeo cujos bytes são detectados como `video/mp4` (`send_service.go`, "Only 'video/mp4' is accepted"); .MOV do iPhone e outros formatos eram recusados e o conector, sem tratar isso como erro definitivo, repetia o mesmo arquivo por 1 hora; (2) o conector esperava só 60 s para baixar o anexo do Chatwoot e para o Evolution subir o vídeo ao WhatsApp (pelo proxy). Agora (`internal/service/video.go`): vídeo que não é MP4 (mesma detecção do Evolution, lib mimetype) é convertido com ffmpeg — remux `-c:v copy` se já for H.264, senão recodifica para H.264 (veryfast, crf 26, ≤1280 px) com áudio AAC e faststart; se a conversão falhar vai como documento (o cliente recebe o arquivo). Download do anexo e `SendMedia` com cliente HTTP de 5 min. Recusa de arquivo pelo Evolution (formato/tamanho, 413) virou erro definitivo com nota na hora: "❌ Arquivo NÃO entregue: o WhatsApp não aceitou o formato ou o tamanho deste arquivo...". `ffmpeg` na imagem (alpine). Testes novos, inclusive conversão real de .MOV (H.264 e MPEG-4) num container com ffmpeg; `go test ./...` ok. Commit `a7752c1` (push só no `allen`; o `customizations/README.md` e o patch 011 de outra sessão ficaram fora do commit). Imagem `ghcr.io/allen-xavier/evolution-go-chatwoot-connector:0.6.9` (ffmpeg testado dentro da imagem com o usuário 65532).
- Decisões tomadas: nada no core do Evolution; conversão só no conector. No app XavierChat, galeria e câmera passam a pedir MP4/JPG ao iPhone (próximo build iOS).
- Pendências: usuário trocar o conector para 0.6.9 no Portainer e testar um vídeo .MOV.
### 2026-11-02 — Claude — Patch 012: confirmar nós `<status>` (instância conectada que não recebe)
- O que foi feito: no WhatsApp 1 (instância `fc4f7a44…`), desde 17:16 UTC não chegava nenhuma mensagem ao Chatwoot, nem as enviadas pelo próprio celular, embora a instância seguisse "Connected" e enviando normalmente. A cada cerca de 50 min o servidor derrubava a conexão com `<stream:error><ack class="status" type="media"/></stream:error>`. A cada reconexão vinha `OfflineSyncPreview` com a fila crescendo (8 → 118 → 236 → 412 itens, 33 mensagens) e nunca `OfflineSyncCompleted`. A instância `7ef3592b…` estava igual (52 mensagens presas). Causa: o WhatsApp manda algumas atualizações de status num nó `<status>`. O `whatsmeow-lib` (submódulo EvolutionAPI, abril/2026) não tem handler para ele, então o nó nunca é confirmado (ack), o servidor encerra o stream e reenvia o mesmo nó. A fila de entrega fica travada para sempre. O whatsmeow oficial corrigiu em `a238105` ("client: handle <status> nodes", 2026-07-20). Patch novo `012-ack-status-nodes.patch` (`whatsmeow-lib/status_node.go`, uma linha em `client.go` e teste). Patches 001–012 aplicados na árvore, `go build ./...` e testes ok (Docker golang:1.25), depois desfeitos. Imagem `ghcr.io/allen-xavier/evolution-go:proxy-safety-v12-20261102` (amd64, `handleStatusNode` conferido no binário). Na mesma imagem entrou o patch `013-ack-all-nodes.patch` (whatsmeow `a7ea563`: confirma também mensagem com erro de leitura, pânico na decriptação e notificação inválida). Patches 001–013, build e testes ok; a imagem v12 foi gerada de novo com os dois patches (digest `sha256:adf26c67…`).
- Decisões tomadas: só o necessário do upstream (confirmar o nó; status de canal/newsletter também só é confirmado, a Evolution não usa). Ler o QR de novo não resolve, porque a sessão está válida e o problema é o nó sem confirmação. Os scripts de patch já aplicam caminhos do submódulo pela raiz (`git apply --check` ok).
- Pendências:
  - Publicar a imagem v12 no serviço `evolution_go_evolution_go` (aprovação do usuário; a v11 continua para voltar atrás). Conferir depois `OfflineSyncCompleted` nas duas instâncias e as mensagens presas chegando ao Chatwoot.
  - Ainda faltam no `whatsmeow-lib` outras correções oficiais desde abril (ex.: `bbe00cd`/`6bb48c0` sobre retry receipts, `2fc844f` reconexão quando o handshake não responde, `56e5ad0` ack do server_sync). Mensagens "Undecryptable" que não voltam são perdidas: 9 hoje, nas instâncias `8da2bca1…` e `b0e4e179…`. Analisar à parte.
- Atualização (2026-11-02): o watchdog do conector não avisou porque dá o teste como confirmado com o próprio evento `SendMessage`. Esse evento é gerado pela evolution-go ao enviar e não passa pelo servidor do WhatsApp. No log, toda sonda foi "acknowledged in" 17–52 ms, inclusive no WhatsApp 1 travado. Correção pendente no conector: confirmar só com sinal vindo do servidor (recibo de entrega da sonda ou eco `Message`) e alertar também quando a fila offline não termina.
- Atualização (2026-11-02, autorizado pelo usuário: "pode publicar as imagens"): a stack `evolution_go` (id 17) foi atualizada pela API do Portainer, trocando só `EVOLUTION_IMAGE` de `proxy-safety-v11-20261023` para `proxy-safety-v12-20261102` (compose igual, `prune: false`). Tarefa nova rodando desde 20:45:17 UTC. Todas as instâncias reconectaram e receberam `OfflineSyncCompleted`. No WhatsApp 1 (`fc4f7a44…`) desceu a fila de 446 itens às 20:45:58; o conector levou 24 mensagens recebidas ao Chatwoot (15 conversas da caixa 1 apareceram entre 20:45 e 20:47). Nenhum `Unknown stream error` depois da troca e nenhum erro no conector. A `7ef3592b…` estava descendo a fila de 144 itens (ela não tem caixa no Chatwoot). A v11 continua no GHCR para voltar atrás.

### 2026-11-02 — Claude — Watchdog do conector 0.7.0 e alertas novos no Grafana
- O que foi feito:
  - O watchdog não avisou do WhatsApp 1 travado por dois motivos. Ele dava o teste como confirmado com o evento `SendMessage`, gerado pela própria evolution-go ao enviar, sem passar pelo servidor (toda sonda "acknowledged in" 17–57 ms). E a mensagem para o próprio número nunca volta ao aparelho que enviou: o log mostra que nenhuma sonda recebeu recibo ou eco, nem nas instâncias saudáveis.
  - `internal/watchdog` reescrito: sem mensagem de teste. Conta os envios a outros chats (eventos `SendMessage`, fora o próprio número e a marca antiga) desde o último evento que veio do servidor (`Message` ou `Receipt`, qualquer tipo). Alerta quando há ≥ 3 envios para ≥ 2 chats e nada volta por 15 min. Checagem a cada 5 min, 1 alerta por hora por instância. Mesmo texto inicial no log (`watchdog ALERT: instance "Nome" (jid)`, que a regra do Grafana lê) e mesmo webhook (`watchdog_alert`, agora com `sends`).
  - Testes novos: o caso de hoje, recibo e mensagem limpando, envio só para o próprio número ou para um único contato não alerta, desconectada não alerta, webhook. `go test ./...` ok. Imagem `ghcr.io/allen-xavier/evolution-go-chatwoot-connector:0.7.0`.
  - Grafana (`ops-portainer/monitoring/grafana-alerting.yaml`): texto novo do alerta do watchdog e duas regras que leem o log da evolution-go:
    - "WhatsApp com fila de mensagens travada": `OfflineSyncPreview` sem `OfflineSyncCompleted` na última hora, por 10 min.
    - "WhatsApp caindo e reconectando": mais de 2 `Disconnected` em 3 h.
    - Hoje as instâncias saudáveis tiveram 0–1 queda em 3,5 h; as travadas, 5–6. As duas consultas foram validadas num Loki 3.5.0 local com linhas de exemplo.
- Decisões tomadas: só alerta, nada é reconectado sozinho. Uma instância parada, que não envia nada, não é coberta pelo watchdog; quem a cobre é a regra da fila travada (o travamento derruba a conexão e gera nova prévia a cada ~50 min).
- Pendências: publicar (aprovação do usuário). O conector vai de `0.6.9` para `0.7.0` na stack `evolution_go`. As regras sobem com `node monitoring/deploy.mjs` no ops-portainer.
- Atualização (2026-11-02, autorizado pelo usuário: "publique os dois"):
  - Conector `0.7.0` publicado na stack `evolution_go` pela API do Portainer, trocando só a linha da imagem do conector e mantendo `EVOLUTION_IMAGE` na v12. A tarefa roda desde 21:07:46 UTC, sem erros no log.
  - Regras do Grafana publicadas com `node monitoring/deploy.mjs`. A primeira tentativa derrubou o Grafana (21:08–21:09 UTC, reinício em ciclo): as consultas novas tinham `Event: …` sem aspas no YAML ("mapping values are not allowed"). Corrigido com aspas simples nas duas `expr` e o arquivo validado com `yaml.safe_load` (17 regras). Publicado de novo; a tarefa roda desde 21:09:34 com "finished to provision alerting" e as regras novas consultando o Loki (200).
  - Com as quedas de hoje, a regra "WhatsApp caindo e reconectando" pode disparar uma vez para EvolutionMichele1 e Michele14. O reinício do Grafana pode gerar "Serviço reiniciando sem parar" (monitoring_grafana).
  - Lição: validar o YAML de provisionamento (`yaml.safe_load`) antes de todo deploy do monitoramento.

### 2026-11-02 — Claude — Análise: atualizações do whatsmeow pendentes (nada implementado)
- O que foi feito: análise a pedido do usuário, sem nenhuma alteração.
  - O `whatsmeow-lib` está em `0923702` (fork EvolutionAPI, base tulir `02ec817` de 27/03/2026). O tulir/whatsmeow tem 173 commits a mais (topo `5403881`, 02/11).
  - O fork EvolutionAPI parou em maio (`bccc4a2`). O Evolution oficial 0.7.2 (julho) trocou o fork pelo whatsmeow oficial (`b572e5b`).
  - Mais importantes para o atendimento:
    - `f331563`: frame dividido remontado com 3 bytes a menos, derruba a conexão.
    - `bb54a07`: panic no decoder com nó estranho.
    - `415df31`: panic no retry receipt derruba o processo inteiro.
    - `bbe00cd`: ack do retry receipt depois do reenvio.
    - `f376da2`: pkmsg sem estado sobrescrevia a sessão, e as mensagens seguintes ficavam "Undecryptable".
    - `4fa3462`, `28bfe53`, `d24d079`: fila de nós e stream error na reconexão.
    - `098bcf7`, `563bcaa`, `19c6103`: LID ↔ telefone.
    - `b572e5b`: pareamento por passkey.
  - Teste de compilação com o tulir `5403881`, numa cópia isolada já apagada:
    - Precisa de Go 1.26 e `go mod tidy`.
    - Só 4 ajustes triviais em `pkg/user/service/user_service.go` (`UpdateBlocklist`/`GetBlocklist` com `dhash`, `SetStatusMessage(types.SetStatusInput)`).
    - Patches 001–011 aplicam limpos; 012/013 ficam obsoletos (já estão no upstream). Testes dos 4 pacotes ok.
    - Perde o limite do pool do Postgres que o fork fazia dentro de `sqlstore.New`; é preciso reaplicar. O JSON da blocklist muda.
    - Risco maior em produção: LID como padrão (`6e4c341`, `4f8f64e`) e conferência de hash de mídia.
  - Mensagem apagada no app que continua no WhatsApp: não é da biblioteca. O conector só trata `message_created` do Chatwoot e ignora `message_updated` (mensagem apagada). A evolution-go já tem `POST /message/delete` (revoke), e o conector guarda o id do WhatsApp de cada mensagem enviada (`chatwoot_message_receipts`, 30 dias).
- Decisões tomadas: nada antes da aprovação do usuário. Não ligar `SynchronousAck` agora: o handler baixa mídia dentro do evento, e um handler preso trava a fila sem ack.
- Pendências: o usuário escolher o plano (patches selecionados agora e/ou migração completa com teste), a rotina de verificação a cada 15 dias e o "apagar para todos" no conector.

### 2026-11-02 — Claude — Patches 014–018 (whatsmeow), conector 0.7.1 (apagar para todos) e rotina quinzenal
- O que foi feito:
  - Patches `014`–`018`: cherry-pick do whatsmeow oficial sobre 012/013, num clone descartável. Detalhes e adaptações no `customizations/README.md`:
    - 014: `f331563`, `bb54a07` e `415df31`.
    - 015: `f376da2`.
    - 016: `098bcf7`, `563bcaa` e `19c6103`.
    - 017: `d24d079`, adaptado porque `doHandshake` devolve só `error`.
    - 018: `bbe00cd`, sem o semáforo de `a5594bf` e sem o wrapper `HandleUnencryptedMessage`.
    - `4fa3462`/`28bfe53` ficaram para a migração completa, porque conflitam com 002/007.
    - Patches 001–018 aplicados na árvore, `go build ./...` e testes ok; depois revertidos em ordem inversa.
    - Imagem `ghcr.io/allen-xavier/evolution-go:proxy-safety-v13-20261102`. Commit `57b7b12`.
  - Conector `0.7.1` (`internal/service/deletes.go`): apagar mensagem no Chatwoot (`message_updated` com `content_attributes.deleted`, outgoing, não privada) vira "apagar para todos" no WhatsApp.
    - Chama `POST /message/delete` com `{chat, messageId}` e o token da instância, uma vez por parte: os vínculos de `chatwoot_message_receipts` e o `source_id` `wa-out:`.
    - O chat é resolvido como no envio, inclusive o 9º dígito via `CheckNumbers`.
    - Prazo de 48 h. Fora do prazo, sem vínculo, WhatsApp recusando ou instância desconectada: nota privada "⚠️ Mensagem apagada só no Chatwoot: ela continua no WhatsApp do cliente (motivo)."
    - Uma vez só: cache de 7 dias e status `deleted` no vínculo.
    - Resposta ainda na fila é cancelada.
    - Mensagem apagada não recebe mais tique de entregue/lida.
    - 12 testes novos; `go vet` e `go test ./...` ok.
    - Imagem `ghcr.io/allen-xavier/evolution-go-chatwoot-connector:0.7.1`.
  - Rotina: tarefa agendada local "evolution-whatsmeow-quinzenal" (dias 1 e 15, 9h). Analisa os commits novos do tulir/whatsmeow e do Evolution oficial, testa compilação e patches numa cópia, escreve aqui e manda o resumo. Nunca publica.
- Decisões tomadas (com o usuário): implementar tudo; Michele14 é a instância de teste da migração completa. O webhook de caixa API do Chatwoot manda todos os eventos (inclusive `message_updated`); nada a configurar, salvo se alguma caixa usar webhook da conta.
- Pendências: publicar a evolution-go v13 e o conector 0.7.1 (aprovação); imagem e ambiente de teste da biblioteca oficial com a Michele14; verificação no GitHub Actions.

### 2026-11-02 — Claude — Migração de teste para o whatsmeow oficial e verificação no GitHub
- O que foi feito:
  - `customizations/whatsmeow-upgrade/` (commit `67fa598`) e o script `prepare.sh`, que troca `whatsmeow-lib` pelo tulir no sha de `UPSTREAM.txt` (`54038813`) e aplica 001–011 e 101–104:
    - `101`: Go 1.26 e `go mod tidy`.
    - `102`: API nova de blocklist e status.
    - `103`: pool do Postgres via `sqlstore.NewWithDB` (25/5/5 min/1 min, como o fork fazia), com testes.
    - `104`: `/user/check` e o envio mantêm o telefone em `jid`/`remoteJid` e põem o LID em `lid`, porque o oficial (`6e4c341`) devolve `@lid` em `JID`. Teste `check_phone_test.go`.
  - Imagem de teste `ghcr.io/allen-xavier/evolution-go:whatsmeow-oficial-teste-20261102`: Go 1.26, build e testes ok. Banco do fork v13 sobe para v16, e o fork abre o v16 (volta possível).
  - Stack de teste `docker-stack.teste.yml` (Portainer "evolution_go_teste"): serviços `evoteste_*` com banco, RabbitMQ e volumes próprios, host `EVOLUTION_TESTE_HOST`, proxy obrigatório. Pede o DNS `evogo-teste.micheledeiansa.trade`; o painel do Cloudflare não carrega na automação, então o usuário cria o registro.
  - `.github/workflows/whatsmeow-check.yml` (commit `b5d0c85`), nos dias 1 e 15 às 12:00 UTC e manual:
    - confere se 001–018 aplicam, compilam e passam nos testes no submódulo fixado;
    - compila o tulir `main` com 001–011 e 102–104 (+ `go mod tidy`, Go 1.26);
    - lista os commits novos desde `UPSTREAM.txt` e abre uma issue com a etiqueta "whatsmeow".
    - As Actions precisam ser ligadas no fork pelo usuário.
  - `.gitattributes`: LF para `customizations/**/*.sh`, `*.patch` e workflows.
- Decisões tomadas: a Michele14 é a instância de teste (usuário). Ela sai da produção antes de conectar no teste, para não haver duas sessões. O proxy exclusivo dela é configurado na tela de proxy do conector de teste (credencial com o usuário). Os riscos de comportamento do oficial (LID no envio, hash de mídia, JSON da blocklist) estão no README da migração.
- Pendências: DNS `evogo-teste`; criar a stack de teste; desconectar a Michele14 da produção; o usuário configurar o proxy e ler o QR; apontar o webhook da caixa 12 do Chatwoot para o conector de teste; observar 2–3 dias. Publicar a v13 e o conector 0.7.1 em produção (aprovação). Ligar as Actions no fork.

### 2026-11-03 — Claude — v13 e conector 0.7.1 em produção; ambiente de teste no ar
- O que foi feito:
  - Produção (stack 17, aprovação do usuário): `EVOLUTION_IMAGE` = `proxy-safety-v13-20261102` e conector `0.7.1`. Subiram às 09:52 UTC. As 9 instâncias conectadas voltaram com `Connected` e `OfflineSyncCompleted`, sem erros.
  - DNS A `evogo-teste.micheledeiansa.trade` → 147.93.191.59, sem proxy. Criado no Cloudflare pelo Chrome; a tela carregou desta vez.
  - Stack "evolution_go_teste" (Portainer id 23) com a imagem `whatsmeow-oficial-teste-20261102` e o conector 0.7.1:
    - chaves e senhas novas e aleatórias (só no Portainer);
    - PROXY_* copiados da stack 17.
  - O RabbitMQ de teste não subia com 0.25 CPU (Erlang estrangulado). Passou para 0.50 CPU e 1024M (commit `d7e7317`).
  - Evolution de teste e conector conectados ao RabbitMQ. `/license/status` = inactive (banco novo).
  - GitHub Actions já estava ligado no fork. Disparei "Verificação quinzenal do whatsmeow" à mão (run 41614564864).
  - Os workflows antigos "Build and Publish Docker Image" e "Publish Chatwoot connector image" falham em todo push. As imagens são publicadas localmente, então não afeta nada.
- Decisões tomadas: não copiar a licença da produção para o teste (a licença é atrelada ao `instance_id`, e copiar arrisca a da produção). A ativação é feita pelo usuário no manager de teste. A Michele14 só sai da produção quando o usuário for ler o QR no teste.
- Pendências:
  - Usuário: ativar a licença em https://evogo-teste.micheledeiansa.trade/manager, configurar o proxy da Michele14 e ler o QR.
  - Logo antes do QR: desconectar a Michele14 (`7ef3592b…`, 553121201708, caixa 12) da produção.
  - Depois: configurar o Chatwoot no conector de teste e apontar o webhook da caixa 12.
  - Ver o resultado do run 41614564864.
  - Desligar ou consertar os workflows antigos de imagem.

### 2026-11-03 — Claude — Teste do whatsmeow oficial com número novo (não a Michele14)
- O que foi feito: licença do ambiente de teste ativada pelo usuário (`/license/status` = active).
- Decisões tomadas: o usuário prefere não mexer na Michele14, que já tem Chatwoot, proxy e VPN configurados. O teste será com um número novo, numa caixa nova do Chatwoot ligada ao conector de teste; a produção não muda. No teste existe só o proxy global (PROXY_* copiados da stack 17). Os proxies por número da produção não foram copiados, e não devem ser, porque cada número tem IP próprio. O número novo precisa de um proxy exclusivo, cadastrado pelo usuário na tela de proxy do teste.
- Pendências: o usuário providenciar o número e o proxy dele. Depois disso: criar a instância no teste, a caixa no Chatwoot e a config do conector; o usuário lê o QR.

### 2026-11-03 — Claude — Instância TesteOficial e caixa do Chatwoot para o teste
- O que foi feito:
  - Instância `TesteOficial` (`a6b99eb2-fa92-4361-957a-c6fbcdaea4c7`) criada na stack de teste. Ao ser criada, ela recebeu o proxy global (PROXY_* sem session id).
  - Caixa API "TesteOficial" (id 20) criada no Chatwoot, com webhook `https://evogo-teste.micheledeiansa.trade/chatwoot/webhook/a6b99eb2-fa92-4361-957a-c6fbcdaea4c7`. Criada pelo store do próprio app do Chatwoot, porque o formulário não respondia à automação.
  - Não li os proxies por número da produção (credenciais).
- Decisões tomadas: o proxy da produção é um só, e o IP exclusivo vem do session id no usuário do proxy. O usuário cadastra o proxy do TesteOficial com um session id novo na tela do conector de teste. A configuração do Chatwoot (token) também é feita pelo usuário. A conexão pode ser por código de pareamento (`/instance/pair`), sem ler QR.
- Pendências:
  - Usuário: proxy com session id novo e config do Chatwoot (conta 1, caixa 20) no conector de teste; só então conectar.
  - Depois: acompanhar 2–3 dias (envio, recebimento, mídia, apagar para todos, LID).

### 2026-11-03 — Claude — Diagnóstico: cliente sem resposta (Marcelo Vianna, WhatsApp 6)
- O que foi feito: o contato +5511953774844 (conversa 15013, caixa 8 "EvolutionMichele6", instância Michele6) mandou "Boa noite" às 08:34 UTC.
  - 08:34:02: a mensagem chegou ilegível ("unavailable"); a whatsmeow pediu a cópia ao celular e gravou o LID→telefone em `whatsmeow_lid_map`.
  - A cópia veio do celular sem `SenderAlt` e sem a troca LID→telefone. O conector esperou o período de carência e criou o contato só com `261370285142254@lid`, sem telefone.
  - O robô (n8n WA, execução 983102) falhou no nó Postgres2 (upsert em `usuarios` por `sender.phone_number` nulo) e parou sem responder.
  - 08:36:05: a mensagem decifrada chegou com o telefone, e o contato foi corrigido depois. O lembrete de cliente sem resposta não disparou porque a conversa não tinha agente.
- Decisões tomadas: a causa é que o conector nasce com `lidResolver = nil`, então não consulta `whatsmeow_lid_map` (mesmo banco) quando o evento vem só com LID. O robô também não tolera telefone nulo.
- Pendências: aprovação do usuário para ligar o `lidResolver` no conector (consulta a `whatsmeow_lid_map`), para fazer o robô tolerar telefone nulo e para responder ao cliente.

### 2026-11-03 — Claude — Conector 0.7.2: contato nunca nasce sem telefone (LID)
- O que foi feito:
  - `repository.NewWhatsmeowLIDResolver(db)` (commit `38ceaf4`): consulta `SELECT pn FROM whatsmeow_lid_map WHERE lid = ?` no mesmo banco da Evolution e passa a ser o `lidResolver` do serviço (antes `nil`).
  - É usado em `resolveEvolutionRemoteJID` e no período de carência do LID. Testes do formato do LID e do telefone.
  - Imagem `evolution-go-chatwoot-connector:0.7.2`.
- Decisões tomadas:
  - O whatsmeow oficial (tulir `main`) também não preenche `SenderAlt` em `ParseWebMessage`/`handlePlaceholderResendResponse`, então a migração não resolveria; a correção fica no conector, que serve às duas versões.
  - Robô do n8n sem mudança: com o telefone garantido no conector, a causa some. O aviso ao administrador (backend XavierChat) cobre o que sobrar.
  - Não atribuir a conversa a agente: o robô atende primeiro (decisão do usuário).
- Pendências: publicar a 0.7.2 (aprovação). A leitura de `whatsmeow_lid_map` na produção para confirmar o caso de 03/11 foi bloqueada pelo controle de leitura de produção (não feita).

### 2026-11-03 — Claude — Aviso aos administradores quando o robô não responde um cliente novo
- O que foi feito:
  - `alerts/unansweredClients.ts` (commit `886aefe`): conversa aberta, sem agente, que **nunca teve resposta** e com o cliente esperando há 10 min → push "⚠️ Cliente sem resposta do robô" para os administradores ativos, uma vez por espera.
    - Usa `alert: 'UNANSWERED_CLIENT_NO_AGENT'`; o toque abre a conversa.
    - A migração 040 cria `admin_alerted_at` e a tabela `conversation_replies`, que guarda as conversas que já tiveram resposta.
  - Conversa com resposta anterior fica de fora (encerramento natural do robô não vira alarme). Também usa `first_reply_created_at` do Chatwoot.
  - 8 testes no arquivo (Postgres local), 451 no total.
  - Imagem `xavierchat-api:robo-sem-resposta-20261103`.
- Decisões tomadas:
  - Caso de origem (03/11, WhatsApp 6): o contato nasceu sem telefone (LID) e o robô parou.
  - Não atribuir a conversa a agente quando faltar telefone: o robô atende antes do agente (decisão do usuário).
  - A causa foi corrigida no conector 0.7.2 (evolution-go).
- Pendências: publicar a API (aprovação). Não muda o app (sem build iOS).
- Atualização (2026-11-03, autorizado pelo usuário: "pode publicar"): conector `0.7.2` publicado na stack 17 (linha da imagem). Rodando desde 10:45:22 UTC, consumidor do RabbitMQ conectado, sem erros.

### 2026-11-03 — Claude — Teste do whatsmeow oficial: TesteOficial conectado e funcionando
- O que foi feito: conferência pelos logs da stack `evolution_go_teste` depois que o usuário conectou o número novo (instância TesteOficial, caixa 20 do Chatwoot):
  - pareamento às 10:24 UTC (`PairSuccess`, `Connected`, `HistorySync`);
  - proxy exclusivo (session id novo) cadastrado às 10:32, em modo fail-closed;
  - mensagem recebida e enviada ao Chatwoot;
  - resposta do robô enviada pelo serviço de envio, com "entregue" (10:57) e "lido" (11:00) vindos do contato em formato LID e aplicados no Chatwoot;
  - sem ERROR nem panic na Evolution de teste; no conector, só os erros da subida (banco e RabbitMQ ainda não prontos).
- Decisões tomadas: o pareamento aconteceu com o proxy global (sem session id) e o exclusivo entrou 8 min depois. Risco baixo, mas no próximo número cadastrar o proxy antes de ler o QR.
- Pendências: observar 2–3 dias:
  - mídia nos dois sentidos (foto, áudio, vídeo, documento);
  - apagar para todos;
  - quedas e reconexão;
  - fila offline (`OfflineSyncCompleted`);
  - contatos só com LID.
  - Depois, decidir a migração das outras instâncias.

### 2026-11-04 — Claude — Conector: vídeo "vermelho" no Chatwoot sem ter falhado (webhook assíncrono)
- O que foi feito:
  - Caso de origem: conversa 14644 (Raquel, WhatsApp 1). Vídeo mp4 de 1,2 MB enviado pela Carol em 03/11 às 23h43 ficou "falhou" com `Net::ReadTimeout`. Cinco minutos depois a cliente respondeu citando o vídeo, então ele foi entregue.
  - Causa: o Chatwoot espera só 5 s pela resposta do webhook (`WEBHOOK_TIMEOUT`, `lib/webhooks/trigger.rb` v4.16.0) e, em caixa API, marca a mensagem como `failed` quando estoura. O conector só respondia depois de baixar o anexo, converter o vídeo e subi-lo ao WhatsApp pelo proxy.
  - `internal/service/dispatch.go`:
    - o webhook grava a mensagem como job de saída (com prazo de 2 min longe do worker de reenvio), responde na hora e envia em segundo plano;
    - uma fila por conversa mantém a ordem das mensagens;
    - o worker pula jobs em andamento;
    - falha temporária fica para o reenvio, como antes;
    - falha definitiva (número sem WhatsApp, arquivo recusado, 1 h sem entregar) agora marca a mensagem como `failed` no Chatwoot (PATCH com `external_error`), além da nota privada.
  - Apagar no Chatwoot: mensagem ainda na fila não é enviada; mensagem que já está sendo enviada segue o caminho normal de apagar para todos.
  - `main.go`: ao parar, espera os envios em andamento (até 15 s); o que não terminar é reenviado pelo próximo processo.
  - Testes:
    - 5 testes novos: resposta antes do envio lento, ordem, apagar na fila, vermelho só na falha definitiva, falha temporária sem vermelho;
    - testes antigos esperam o envio em segundo plano;
    - `go vet`, `go test ./...` e `go test -race ./...` ok (Go 1.25 em container).
- Decisões tomadas:
  - Não aumentar o `WEBHOOK_TIMEOUT` do Chatwoot: só adiaria o problema para vídeos maiores.
  - Sem mudança na Evolution nem nas instâncias.
- Pendências:
  - Commit, push no `allen` e imagem `0.7.3` (aguardando aprovação).
  - Atualizar a stack no Portainer (usuário).
  - Depois do deploy, mandar um vídeo de teste e conferir que não fica vermelho.
- Atualização (2026-11-04, autorizado pelo usuário: "pode publicar e atualizar a stack no portainer"):
  - Commit `baef8d1` enviado para o `allen`.
  - Imagem `0.7.3` gerada localmente e enviada ao GHCR (`sha256:c762aeac…`).
  - Stack 17 (`evolution_go`) atualizada pelo Chrome do usuário: só a linha da imagem do conector mudou, sem prune e sem pull das outras imagens. A Evolution não reiniciou.
  - Conector rodando desde 14:43:33 UTC, HTTP e consumidor do RabbitMQ conectados.
  - Primeira mensagem do Chatwoot (441074) passou pelo novo envio às 14:46 sem erro nem reenvio.
  - Falta: um vídeo real enviado pelo Chatwoot sem ficar vermelho.
  - A stack de teste (`evolution_go_teste`) continua com o conector 0.7.1.

### 2026-11-05 — Claude — Por que a mensagem do watchdog parou de chegar nos WhatsApp
- O que foi feito:
  - Pergunta do usuário: a mensagem do watchdog parou de chegar nos WhatsApp, no Evolution original e no de teste.
  - Causa: o watchdog antigo (até o conector 0.6.9) mandava a cada 15 min uma mensagem `[connector-watchdog]` para o próprio número. Ela foi retirada no conector 0.7.0 (commit `14f62a8`), publicado em 02/11 às 21:07 UTC. A stack de teste roda o 0.7.1, então também não manda mais.
  - Motivo da retirada: essa mensagem não provava nada. Ela era "confirmada" pelo próprio evento de envio, e a mensagem para o próprio número nunca volta ao aparelho. Em 02/11 o WhatsApp 1 ficou 3 h travado com o teste dando "ok".
  - O watchdog continua ligado nos dois bancos (`watchdog_enabled=true`, URL do webhook definida). Agora ele observa em silêncio e só avisa quando há problema: ≥ 3 envios para ≥ 2 conversas sem nada voltar em 15 min. O aviso vai para o log (regra do Grafana → Telegram) e para o webhook.
  - Nos últimos 4 dias o conector original não registrou nenhum alerta do watchdog.
- Decisões tomadas: nada mudou; resposta ao usuário.
- Pendências: se o usuário quiser um sinal visível de "estou vivo", criar um resumo diário no Telegram ou no WhatsApp. Não voltar a usar a mensagem de 15 min.

### 2026-11-14 — Claude — Balanço do teste do whatsmeow oficial (TesteOficial, 03–12/11)
- O que foi feito (só leitura: logs da stack `evolution_go_teste` pelo `portainer.mjs`, Chatwoot pelo n8n com fluxo temporário arquivado `jKRtBxQwl5xkyFiN`):
  - Linha do tempo (UTC): pareou 03/11 10:24; "403: primary device was logged out" 03/11 17:47 (7 h depois, sem pedido nosso; o proxy exclusivo entrou 8 min depois do pareamento, o que pode ter pesado); pareou de novo 04/11 09:59 e ficou até 12/11 20:08, quando o usuário tirou o número. Em 14/11 13:52 o número 553134001439 foi pareado na produção como Michele4 (`a5cd7d74…`), com proxy fail-closed, recebendo mensagens.
  - Sem panic nem ERROR na Evolution de teste em 11 dias; 378 WARN, todos inofensivos (webhook desligado, eventos sem tratamento).
  - 75 quedas, todas "websocket: failed to read frame header: EOF"; 74 voltaram sozinhas (mediana 18 s). A produção tem o mesmo padrão (5 a 10 por número nas últimas 24 h).
  - 28 mensagens "Undecryptable": as 28 chegaram decifradas em seguida. Produção, 24 h: 62, das quais 2 sem recuperação visível.
  - API: 711 `/send/text` e 31 `/send/media` todos 200; 3 `/user/check` 200; 2 `/message/delete` 200. Os 404 são robôs de varredura no host público `evogo-teste`.
  - Chatwoot caixa 20: 53 conversas, 747 recebidas e 747 enviadas, nenhuma com falha; fotos (25 recebidas, 27 enviadas), áudios (11/4) e documentos (6 recebidos). Nenhum vídeo passou pelo teste.
  - Conector de teste (0.7.1): os únicos ERROR depois da subida são mensagens enviadas pela caixa 20 com o número já fora (438107 em 03/11; 460834 e 461261 em 12/11, escritas em conversas antigas depois que o cliente já estava em outra caixa) e duas apagadas antes do envio.
  - O tulir/whatsmeow tem 19 commits depois do sha testado (`5403881`), até 13/11 (reconexão/keepalive, app state, recibos).
  - Produção: a Evolution (`proxy-safety-v13-20261102`, limite 1 GB) teve 3 tarefas encerradas com código 137, a última em 07/11 20:35 UTC (não investigado).
- Decisões tomadas: só relatório. Recomendado subir na produção exatamente a imagem testada (`whatsmeow-oficial-teste-20261102`), mantendo o conector 0.7.3, e deixar os 19 commits novos para a rotina quinzenal com novo teste. Volta: trocar a imagem de novo para `proxy-safety-v13-20261102` (banco v16 é aberto pelo fork).
- Pendências: aprovação do usuário para trocar a imagem da stack 17; depois, mandar um vídeo de teste; desligar a stack `evolution_go_teste` quando a produção estiver estável.
- Atualização (2026-11-14, usuário: "Pode trocar agora"):
  - Stack 17 (`evolution_go`), pelo Chrome do usuário: só a variável `EVOLUTION_IMAGE`, de `proxy-safety-v13-20261102` para `whatsmeow-oficial-teste-20261102` (mesmo arquivo, Prune e PullImage desligados; conector 0.7.3 sem mudança). A stack não tem `update_config`, então o Swarm para a antiga antes de subir a nova.
  - Nova Evolution no ar às 14:27:14 UTC ("Running auto-migration"); os 11 números que estavam conectados voltaram entre 14:27:18 e 14:27:47 com `Connected` e `OfflineSyncCompleted`. Sem panic nem ERROR.
  - Duas respostas do Chatwoot enviadas durante a troca (465590 Michele13, 465591 Michele2) ficaram para reenvio e saíram às 14:28, com "entregue" e "lido".
  - A instância `b0d168c7…` (553134001438) não voltou porque já estava deslogada desde 13:30 UTC (LoggedOut antes da troca).
- Pendências: o usuário decidir se reconecta o 553134001438 por QR; mandar um vídeo de teste; desligar a stack `evolution_go_teste` depois de alguns dias estáveis; levar os 19 commits novos do tulir pela rotina quinzenal com novo teste. Volta, se precisar: `EVOLUTION_IMAGE` = `proxy-safety-v13-20261102`.
- Atualização (2026-11-14, aprovado pelo usuário): stack `evolution_go_teste` (Portainer 23) removida às 14:53 UTC, volumes mantidos; o XavierChat não consulta mais o conector de teste (`EVOLUTION_CONNECTOR_2_*` removidas da stack 18). TesteOficial marcado "Não usar" no app pelo usuário.
- Atualização (2026-11-14, usuário: "Pode fazer o Github e o endereço no cloudflare"): registro DNS A `evogo-teste.micheledeiansa.trade` (147.93.191.59) excluído no Cloudflare pelo painel. Commits `0b15795`, `ca747ce` e `077c804` enviados ao `allen`. No XavierChat, `6bbfae4`, `988782f` e `8521211` enviados ao `origin`. Os volumes da stack de teste continuam no servidor.
- Atualização (2026-11-14, usuário: "Pode apagar os volumes"): os 4 volumes da stack de teste (`evolution_go_teste_evoteste_instances`, `_postgres_data`, `_rabbitmq_data`, `_logs`), sem uso, foram apagados pelo Portainer. Nada da produção foi tocado. Do ambiente de teste não sobra nada no servidor; a imagem `whatsmeow-oficial-teste-20261102` continua, porque é a da produção.

### 2026-11-22 — Claude — Conector: mensagem antiga entregue de novo não vira mensagem nova
- O que foi feito (usuário: "Sim, corrija"): o usuário ligou o celular do Michele11 (instância `b0d168c7…`) e viu uma resposta do robô ao número dele (+55 31 9329-1010) para um "Olá" que não tinha mandado hoje. O "Olá" de 22/11 16:36 UTC tinha o mesmo ID (`2A8E9EE5E387304180A0`) do "Olá" de 20/11 13:18 UTC: o WhatsApp entregou de novo a mensagem quando o aparelho voltou. O conector só barrava repetidas pelo cache em memória de 24 h, então a mensagem foi criada de novo no Chatwoot (conversa 8650) e o robô respondeu duas vezes (16:37 e 16:44). Nas conversas do Michele11 do dia, só essa teve repetição.
  - Tabela nova `chatwoot_synced_messages` (instance_id, source_id, created_at; AutoMigrate). Depois do cache de 24 h, `syncEvolutionEventToChatwoot` grava o `wa-in:`/`wa-out:` da mensagem; se já existia, pula com o log "Skipping WhatsApp message already synced earlier". Se a criação no Chatwoot falhar, o registro é apagado junto com o cache, para a nova tentativa passar. Erro ao gravar não bloqueia a sincronização (só aviso no log).
  - Registros com mais de 30 dias saem na limpeza dos recibos (mesmo intervalo).
  - Teste novo `TestOldMessageDeliveredAgainIsNotSyncedTwice` (o caso de hoje e a nova tentativa depois de falha). `go vet` e `go test ./...` ok (Docker golang:1.25).
  - Imagem `ghcr.io/allen-xavier/evolution-go-chatwoot-connector:0.7.4` (amd64). Stack 17 (`evolution_go`), pelo Chrome: só a linha `image` do conector (antes 0.7.3, que é a volta), Prune e PullImage desligados. Conector novo no ar às 16:53:24 UTC; a Evolution não reiniciou.
- Decisões tomadas: guardar no banco do conector em vez de consultar o Chatwoot (a lista de mensagens do Chatwoot só traz as mais recentes). As mensagens anteriores à publicação não estão na tabela; a proteção vale daqui para frente.
- Pendências: nenhuma. Commit local; push para o `allen` só com aprovação.
