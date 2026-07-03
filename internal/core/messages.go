package core

// User-facing message strings, centralized for localization.
//
// Currently Portuguese (Brazil). All reader-facing copy lives here so it can be
// translated in one place; to support multiple languages later, turn these into
// per-language catalogs keyed by the user's language.
//
// Constants ending in "F" are fmt.Sprintf format templates — keep their verbs
// (%s, %d, %v, %%) intact at call sites.

const (
	// Generic errors (sent via sendError, which prefixes "❌ ").
	// Shown when the bot hits an unexpected snag (a crash or a failed send) so
	// the user knows it's a temporary hiccup on our side, not something they did.
	msgErrTryAgainLater = "Estamos com uma instabilidade momentânea por aqui. 🛠️\n\nJá estou verificando — tente novamente em alguns minutos."
	msgErrGeneric       = "Desculpe, encontrei um erro. Tente novamente."
	msgErrDidntUnderstand    = "Desculpe, não entendi. Diga \"ajuda\" para ver o que posso fazer."
	msgErrLookUpBooks        = "Falha ao buscar os livros"
	msgErrListBooks          = "Falha ao listar os livros"
	msgErrGetProgress        = "Falha ao obter o progresso de leitura"
	msgErrGetBookInfo        = "Falha ao obter informações do livro"
	msgErrGetPausedReadings  = "Falha ao obter leituras pausadas"
	msgErrGetFirstChunk      = "Falha ao obter o primeiro trecho"
	msgErrSendChunk          = "Falha ao enviar o trecho"
	msgErrDBCheckProgress    = "Erro de banco de dados ao verificar o progresso de leitura"
	msgErrProcessQuestionCtx = "Falha ao processar a pergunta com o contexto do livro"
	msgErrProcessPDF         = "Desculpe, não consegui processar esse PDF. Tente um arquivo diferente."

	// Formatted errors (sendError + Sprintf).
	msgErrResumeReadingF = "Falha ao retomar a leitura: %v"
	msgErrStartReadingF  = "Falha ao iniciar a leitura: %v"
	msgErrGetChunkF      = "Falha ao obter o trecho: %v"
	msgErrPauseF         = "Falha ao pausar: %v"
	msgErrResumeF        = "Falha ao retomar: %v"
	msgErrSetSpeedF      = "Falha ao definir a velocidade: %v"

	// Reading flow.
	msgResumedF             = "▶️ **Retomado: %s**\n\nProgresso: %d/%d trechos (%d%%)\n\nÉ só dizer \"próximo\" quando quiser continuar."
	msgAutoPausedSuffixF    = "\n\n⏸️ %d outro(s) livro(s) pausado(s) automaticamente."
	msgNowActiveBookF       = "📖 **%s** agora é o seu livro ativo.\n\n⏸️ %d outro(s) livro(s) pausado(s). É só dizer \"próximo\" para continuar."
	msgAlreadyReading       = "📖 Você já está lendo este livro! É só dizer \"próximo\" para continuar."
	msgStartedReadingF      = "📖 **Leitura iniciada: %s**\n\nTrecho 1/%d enviado!\n\nÉ só dizer \"próximo\" para o próximo trecho.\nPergunte o que quiser sobre o que você já leu!"
	msgNotReadingStart      = "📚 Você não está lendo nenhum livro no momento.\n\nDiga \"começar <título do livro>\" para iniciar!"
	msgNotReadingShort      = "📚 Você não está lendo nenhum livro no momento."
	msgCongratulationsF     = "🎉 **Parabéns!**\n\nVocê terminou de ler **%s**!\n\nDiga \"listar livros\" para ver o que mais está disponível."
	msgSendingMoreChunksF   = "📖 Enviando mais %d trecho(s) em segundo plano..."
	msgFailedGetChunkRetryF = "❌ Falha ao obter o trecho %d. Diga \"próximo\" para tentar novamente."
	msgFailedSendChunkRetry = "❌ Falha ao enviar o trecho. Diga \"próximo\" para tentar novamente."
	msgChunkProgressF       = "📖 %d trecho(s) enviado(s) | Progresso: %d/%d (%d%% concluído)"

	// Pause / resume.
	msgPausedF             = "⏸️ **Pausado**\n\n%s foi pausado.\nDiga \"retomar\" quando estiver pronto."
	msgNoPausedBooks       = "📚 Você não tem nenhum livro pausado.\n\nDiga \"listar livros\" para ver o que está disponível e depois \"começar <título do livro>\"."
	msgPausedBooksHeader   = "📚 **Livros Pausados**\n\n"
	msgPausedBooksIntro    = "Você tem vários livros pausados. Diga \"começar <título do livro>\" para escolher um:\n\n"
	msgPausedBookItemF     = "%d. **%s**\n"
	msgPausedBookProgressF = "   Progresso: %d/%d trechos (%d%%)\n\n"

	// Speed.
	msgSpeedAtLeast1 = "❌ A velocidade deve ser de pelo menos 1."
	msgSpeedAtMostF  = "❌ A velocidade deve ser no máximo %d (para evitar spam na API).\n\nTente um valor entre 1 e %d."
	msgSpeedUpdatedF = "⚡ **Velocidade de Leitura Atualizada**\n\n%s agora enviará %d mensagem(ns) por vez.\nDiga \"próximo\" para continuar."

	// Feedback.
	msgFeedbackThanks = "💛 Obrigado pelo seu feedback! Ele foi registrado e ajuda muito a melhorar o AIBook."
	msgFeedbackEmpty  = "💬 Claro! É só me contar o que você achou — pode escrever sua sugestão ou crítica que eu registro."

	// Rate limiting — shown once when a user sends messages too quickly.
	msgRateLimited = "🚦 Calma aí! Você está enviando mensagens muito rápido. Aguarde alguns instantes e tente de novo. 😊"

	// Fallback used when a book's title can't be resolved.
	msgDefaultBookTitle = "seu livro"

	// Q&A answer prefixes (the answer body itself comes from the AI agent).
	msgBookAnswerPrefix    = "📚 "
	msgGeneralAnswerPrefix = "🤖 "
	msgAIErrorF            = "❌ **Erro de IA**\n\nNão consegui processar sua pergunta agora.\n\nErro: %v\n\nDiga \"ajuda\" para ver o que posso fazer."

	// Status.
	msgNoActiveSessions = "📊 **Nenhuma Sessão de Leitura Ativa**\n\nVocê não está lendo nenhum livro no momento.\nDiga \"listar livros\" para ver o que está disponível e depois \"começar <título do livro>\"."
	msgStatusHeader     = "📊 **Seu Progresso de Leitura**\n\n"
	msgStatusActive     = "▶️ Ativo"
	msgStatusPaused     = "⏸️ Pausado"
	msgStatusTitleF     = "**%s**\n"
	msgStatusStatusF    = "  Status: %s\n"
	msgStatusProgressF  = "  Progresso: %d/%d trechos (%d%%)\n"
	msgStatusSpeedF     = "  Velocidade: %d mensagem(ns) por vez\n\n"
	msgStatusFooter     = "Diga \"próximo\" para continuar lendo!"

	// Help.
	msgHelp = `📚 **Urso Leitor**

Apenas me diga o que você quer fazer — sem comandos.

Experimente coisas como:
• "próximo" ou "continuar" — enviar a próxima parte do seu livro
• "começar Vidas Secas" — iniciar (ou trocar para) um livro pelo nome
• "pausar" / "retomar" — controlar sua sessão de leitura
• "listar livros" — ver o que está disponível
• "onde eu estou?" — verificar seu progresso
• "enviar 3 por vez" — mudar a velocidade dos trechos
• "quero deixar um feedback" — enviar uma sugestão ou crítica

Ou simplesmente me pergunte algo sobre o que você já leu!`

	// Appended to the help text when PDF uploads are enabled on this server.
	msgHelpUploads = "\n\n📎 Quer ler um livro seu? É só me enviar um PDF que eu adiciono à sua biblioteca privada."

	// Library / uploads.
	msgNoBooksAvailable     = "📚 Ainda não há livros disponíveis.\n\nEnvie um PDF para adicionar um à sua biblioteca privada, ou aguarde novos livros públicos."
	msgAvailableBooksHeader          = "📚 **Livros Disponíveis:**\n\n"
	msgAvailableBooksHeaderCategoryF = "📚 **Livros — %s:**\n\n"
	msgBookItemF                     = "%d. **%s**%s por %s\n"
	msgBookCategoryF                 = "   Categoria: %s\n"
	msgAvailableBooksFooter          = "Diga \"começar <título do livro>\" para começar a ler. 🔒 marca seus envios privados."
	msgNoBooksInCategoryF            = "📚 Nenhum livro encontrado na categoria \"%s\".\n\nDiga \"listar livros\" para ver todos."
	msgPageFooterF                   = "📄 Página %d/%d (%d livros)\nUse os botões abaixo para navegar, ou diga \"buscar <título>\" para procurar."

	// Reading-flow button: continue to the next chunk without typing.
	msgBtnNextChunk = "▶️ Próximo"

	// Book-list navigation buttons (WhatsApp interactive; ignored elsewhere).
	msgBtnPrev       = "◀ Anterior"
	msgBtnNext       = "Próxima ▶"
	msgBtnCategories = "📂 Categorias"
	msgNavPromptF    = "📄 Página %d/%d"

	// Categories listing.
	msgCategoriesHeader = "📂 **Categorias disponíveis:**\n\n"
	msgCategoryItemF    = "• %s\n"
	msgCategoriesFooter = "\nDiga \"listar <categoria>\" para ver os livros de uma categoria."
	msgNoCategories     = "📂 Ainda não há categorias definidas.\n\nDiga \"listar livros\" para ver tudo."
	msgSearchResultsHeaderF          = "🔍 **Resultados para \"%s\"** (%d encontrados):\n\n"
	msgSearchEmpty                   = "🔍 Diga \"buscar <título ou autor>\" para procurar um livro."
	msgSearchFooter                  = "\nDiga \"começar <título>\" para iniciar a leitura."
	msgUploadsNotEnabled    = "📎 O envio de PDFs não está habilitado neste servidor. Fale com o administrador."
	msgOnlyPDF              = "📎 Por enquanto só consigo processar arquivos PDF. Envie um anexo .pdf."
	msgAddingToLibraryF     = "📥 Adicionando **%s** à sua biblioteca... isso pode levar um momento."
	msgAddedToLibraryF      = "✅ **%s** adicionado à sua biblioteca (%d trechos).\n\nDiga \"começar %s\" para começar a ler."
	msgUntitled             = "Sem título"

	// Routing / start.
	msgOutOfScope          = "Sou um companheiro de leitura, então só posso ajudar com o livro que você está lendo. Pergunte sobre o seu livro atual, ou diga \"listar livros\" para começar um novo."
	msgWhichBookToStart    = "Qual livro você gostaria de começar? Diga \"listar livros\" para ver as opções."
	msgNoBookMatchF        = "📚 Não encontrei nenhum livro correspondente a \"%s\". Diga \"listar livros\" para ver o que está disponível."
	msgMultipleBooksMatchF = "📚 Vários livros correspondem a \"%s\". Qual deles?\n\n"
	msgBookByAuthorItemF   = "%d. **%s** por %s\n"

	// Q&A fallbacks emitted before the AI agent is invoked.
	msgNotStartedBook = "Você ainda não começou a ler este livro! É só dizer \"próximo\" para começar."
)

// msgSpoilerResponses are randomized refusals when a question is about content
// the reader hasn't reached yet.
var msgSpoilerResponses = []string{
	"Não posso responder isso — ainda não li até essa parte! 😊",
	"Sem spoilers! Só sei o que lemos juntos até agora.",
	"Não sei, ainda não cheguei lá! Vamos continuar lendo para descobrir.",
	"Isso parece estar além de onde estamos. Vamos descobrir juntos!",
}
