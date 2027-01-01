package ports

import (
	"context"
	"time"

	"firebase.google.com/go/v4/auth"
	"github.com/vkhangstack/hexagonal-architecture/internal/core/domain"
)

type AuthService interface {
	ValidateToken(authHeader string, jwtSecret string) (string, string, error)
	GenerateAuthTokens(userID string) (*domain.LoginResponse, error)
}

// AuthorizationService evaluates RBAC policy decisions and manages per-user permissions.
type AuthorizationService interface {
	IsAllowed(ctx context.Context, input domain.AuthzInput) (domain.AuthzResult, error)
	// SyncUserRole ensures g(userID, role) exists so the user inherits role policies.
	SyncUserRole(userID, role string) error
	// GrantPermission adds a direct user-level policy: p(userID, resource, action).
	GrantPermission(userID, resource, action string) error
	// RevokePermission removes a direct user-level policy.
	RevokePermission(userID, resource, action string) error
	// GetUserPermissions returns all direct policies for a user (not inherited from role).
	GetUserPermissions(userID string) [][]string
	// AssignRole grants a user membership in an RBAC role (g(userID, role)), so the user
	// immediately inherits that role's whole permission set.
	AssignRole(userID, role string) error
	// UnassignRole removes a user's membership in an RBAC role.
	UnassignRole(userID, role string) error
	// GetUserRoles returns the RBAC roles a user is currently a member of.
	GetUserRoles(userID string) []string
}

// MenuService builds the navigation menu filtered by role permissions.
type MenuService interface {
	GetMenu(ctx context.Context, role string) (*domain.MenuResponse, error)
}

type MessengerService interface {
	CreateMessage(userID string, message domain.Message) error
	ReadMessage(id string) (*domain.Message, error)
	ReadMessages() ([]*domain.Message, error)
	UpdateMessage(id string, message domain.Message) error
	DeleteMessage(id string) error
}

type MessengerRepository interface {
	CreateMessage(userID string, message domain.Message) error
	ReadMessage(id string) (*domain.Message, error)
	ReadMessages() ([]*domain.Message, error)
	UpdateMessage(id string, message domain.Message) error
	DeleteMessage(id string) error
}

type CustomerService interface {
	CreateUser(email, password string) (*domain.Customer, error)
	ReadUser(id uint64) (*domain.Customer, error)
	ReadUsers() ([]*domain.Customer, error)
	UpdateUser(id, email, password string) error
	DeleteUser(id uint64) error
	LoginUser(email, password string) (*domain.LoginResponse, error)
	UpdateMembershipStatus(id uint64, status bool) error
}

type CustomerRepository interface {
	CreateUser(email, password string) (*domain.Customer, error)
	ReadUser(id uint64) (*domain.Customer, error)
	ReadUsers() ([]*domain.Customer, error)
	UpdateUser(id, email, password string) error
	DeleteUser(id uint64) error
	LoginUser(email, password string) (*domain.LoginResponse, error)
	UpdateMembershipStatus(id uint64, status bool) error
}

type AccountRepository interface {
	CreateAccount(ctx context.Context, account domain.Account) (*domain.Account, error)
	FindAccountByUsername(ctx context.Context, username string) (*domain.Account, error)
	FindAccountByEmail(ctx context.Context, email string) (*domain.Account, error)
	LoginAccount(ctx context.Context, username, password string) (*string, error)
	ProfileAccount(ctx context.Context, userID string) (*domain.Account, error)
	CheckAccountExists(ctx context.Context, username string) (bool, error)
	CheckAccountIsBlocked(ctx context.Context, username string) (bool, error)
	CheckAccountTemporarilyBlocked(ctx context.Context, username string) (bool, error)
	SetAccountTemporarilyBlocked(ctx context.Context, username string, duration time.Duration) error
	SetAccountBlocked(ctx context.Context, username string, blocked bool) error
	IncrementFailedLoginAttempts(ctx context.Context, username string) error
	ResetFailedLoginAttempts(ctx context.Context, username string) error
	GetRoleByUserID(ctx context.Context, userID string) (string, error)
	ListAccounts(ctx context.Context) ([]*domain.Account, error)
	GetAccountByID(ctx context.Context, id string) (*domain.Account, error)
	UpdateAccountRecord(ctx context.Context, account domain.Account) (*domain.Account, error)
	DeleteAccount(ctx context.Context, id string) error
}

type AccountService interface {
	CreateAccountRoot(ctx context.Context) error
	LoginAccount(ctx context.Context, username, password string) (*domain.LoginResponse, error)
	ProfileAccount(ctx context.Context, userID string) (*domain.Account, error)
	ListAccounts(ctx context.Context) ([]domain.AccountResponse, error)
	// ListAssignees returns the active accounts a task can be assigned to.
	ListAssignees(ctx context.Context) ([]domain.AssigneeResponse, error)
	GetAccount(ctx context.Context, id string) (*domain.AccountResponse, error)
	// actorIsRoot lets the root superadmin assign the root role to another account;
	// everyone else is blocked from ever granting root.
	CreateAccount(ctx context.Context, req domain.CreateAccountRequest, actorIsRoot bool) (*domain.AccountResponse, error)
	UpdateAccount(ctx context.Context, id string, req domain.UpdateAccountRequest, actorIsRoot bool) (*domain.AccountResponse, error)
	DeleteAccount(ctx context.Context, id string) error
	InviteAccount(ctx context.Context, req domain.InviteAccountRequest, actorIsRoot bool) (*domain.AccountResponse, error)
}

// RoleService manages the runtime-editable Casbin role permission matrix (Part B).
type RoleService interface {
	ListRoles() []domain.RoleInfo
	GetRolePermissions(role string) (*domain.RolePermissions, error)
	UpdateRolePermissions(role string, req domain.UpdateRolePermissionsRequest) error
}

type PaymentService interface {
	CreateCheckoutSession(userID string, payment domain.Payment) error
	// ProcessPaymentWithStripe(userID string, payment domain.Payment) error
}

type PaymentRepository interface {
	CreateCheckoutSession(userID string, payment domain.Payment) error
	// ProcessPaymentWithStripe(userID string, payment domain.Payment) error
}

type FirebaseRepository interface {
	// InitializeAppWithServiceAccount() *firebase.App
	GetUser(ctx context.Context, id string) *auth.UserRecord
	ListUsers(ctx context.Context)
}

type TagRepository interface {
	CreateTag(ctx context.Context, tag domain.Tag) (*domain.Tag, error)
	GetTagBySlug(ctx context.Context, slug string) (*domain.Tag, error)
	ListTags(ctx context.Context, authorID string, tagType string) ([]*domain.Tag, error)
	AttachTags(ctx context.Context, postID string, tagIDs []string) error
	DetachTags(ctx context.Context, postID string) error
	GetTagByID(ctx context.Context, id string) (*domain.Tag, error)
	DeleteTag(ctx context.Context, id string) error
}

type TagService interface {
	CreateTag(ctx context.Context, authorID string, req domain.CreateTagRequest) (*domain.Tag, error)
	ListTags(ctx context.Context, authorID string, tagType string) ([]*domain.Tag, error)
	GetTagByID(ctx context.Context, id string) (*domain.Tag, error)
	DeleteTag(ctx context.Context, id string) error
}

type BlogCategoryRepository interface {
	CreateCategory(ctx context.Context, category domain.BlogCategory) (*domain.BlogCategory, error)
	GetCategory(ctx context.Context, id string) (*domain.BlogCategory, error)
	GetCategoryBySlug(ctx context.Context, slug string) (*domain.BlogCategory, error)
	ListCategories(ctx context.Context) ([]*domain.BlogCategoryWithPostCount, error)
	ListCategoriesCursor(ctx context.Context, cursor string, limit int) ([]*domain.BlogCategoryWithPostCount, *string, error)
	UpdateCategory(ctx context.Context, category domain.BlogCategory) (*domain.BlogCategory, error)
	DeleteCategory(ctx context.Context, id string) error
}

type BlogPostRepository interface {
	CreatePost(ctx context.Context, post domain.BlogPost, tagIDs []string) (*domain.BlogPost, error)
	GetPost(ctx context.Context, id string) (*domain.BlogPost, error)
	GetPostBySlug(ctx context.Context, slug string) (*domain.BlogPost, error)
	ListPosts(ctx context.Context, filter domain.BlogPostFilter) ([]*domain.BlogPost, int, error)
	ListPostsCursor(ctx context.Context, filter domain.BlogPostFilter, cursor string, limit int) ([]*domain.BlogPost, *string, int, error)
	UpdatePost(ctx context.Context, post domain.BlogPost, tagIDs []string) error
	DeletePost(ctx context.Context, id string) error
	IncrementViewCount(id string) error
	CountPostsByCategory(ctx context.Context, categoryID string) (int, error)
}

type BlogCategoryService interface {
	CreateCategory(req domain.CreateBlogCategoryRequest) (*domain.BlogCategory, error)
	GetCategory(ctx context.Context, id string) (*domain.BlogCategoryWithPostCount, error)
	ListCategories(ctx context.Context) ([]*domain.BlogCategory, error)
	UpdateCategory(ctx context.Context, id string, req domain.UpdateBlogCategoryRequest) (*domain.BlogCategory, error)
	DeleteCategory(ctx context.Context, id string) error
}

type BlogPostService interface {
	CreatePost(authorID string, req domain.CreateBlogPostRequest) (*domain.BlogPost, error)
	GetPost(ctx context.Context, id string) (*domain.BlogPost, error)
	GetPostBySlug(ctx context.Context, slug string) (*domain.BlogPostBySlugResponse, error)
	ListPosts(ctx context.Context, filter domain.BlogPostFilter) ([]*domain.BlogPost, int, error)
	UpdatePost(ctx context.Context, id string, req domain.UpdateBlogPostRequest) error
	DeletePost(ctx context.Context, id string) error
	PublishPost(ctx context.Context, id string) error
}

type UploadService interface {
	UploadFile(ctx context.Context, fileName string, fileData []byte) (string, error)
	UploadFileWithBucket(ctx context.Context, bucketName string, fileName string, fileData []byte) (string, error)
	DeleteFile(ctx context.Context, fileKey string) error
	DeleteFileWithBucket(ctx context.Context, bucketName string, fileKey string) error
	PublicURL(key string, bucket string) string
}

type RateLimiter interface {
	Allow(ip string) bool
}

type TaskRepository interface {
	CreateTask(ctx context.Context, task domain.Task) (*domain.Task, error)
	GetTaskByID(ctx context.Context, id string) (*domain.Task, error)
	// GetTaskByOwner returns the task only if ownerID created it.
	GetTaskByOwner(ctx context.Context, ownerID, id string) (*domain.Task, error)
	// GetTaskVisibleTo returns the task only if userID created it or is assigned to it.
	GetTaskVisibleTo(ctx context.Context, userID, id string) (*domain.Task, error)
	GetTaskByTaskID(ctx context.Context, taskID string) (*domain.Task, error)
	UpdateTask(ctx context.Context, id string, updates domain.Task) (*domain.Task, error)
	DeleteTask(ctx context.Context, id string) error
	ListTasks(ctx context.Context, filter domain.TaskFilter) ([]*domain.Task, int, error)
	ListTasksCursor(ctx context.Context, filter domain.TaskFilter, cursor string, limit int) ([]*domain.Task, *string, int, error)
	ListAllTasks(ctx context.Context) ([]*domain.Task, error)
	CountTasksByStatus(ctx context.Context, ownerID string, status domain.TaskStatus) (int, error)
	CountTasksByPriority(ctx context.Context, ownerID string, priority domain.TaskPriority) (int, error)
	GetCount(ctx context.Context) (int, error)
	// ListDueReminderTasks returns tasks with notice enabled whose reminder_at has passed
	// (reminder_at <= before) and hasn't been cleared yet.
	ListDueReminderTasks(ctx context.Context, before time.Time) ([]*domain.Task, error)
}

type TaskService interface {
	CreateTask(ctx context.Context, authorID string, req domain.CreateTaskRequest) (*domain.Task, error)
	GetTask(ctx context.Context, userID, id string) (*domain.Task, error)
	UpdateTask(ctx context.Context, ownerID, id string, req domain.UpdateTaskRequest) (*domain.Task, error)
	DeleteTask(ctx context.Context, ownerID, id string) error
	ListTasks(ctx context.Context, filter domain.TaskFilter) ([]*domain.Task, int, error)
	ListTasksCursor(ctx context.Context, filter domain.TaskFilter, cursor string, limit int) ([]*domain.Task, *string, int, error)
	ListAllTasks(ctx context.Context) ([]*domain.Task, error)
	GetTaskStatistics(ctx context.Context, ownerID string) (map[string]interface{}, error)
}
type SearchEngineRepository interface {
	IndexDocument(indexName string, document interface{}) error
	Search(indexName string, query string, limit int) ([]map[string]interface{}, error)
}

type SearchEngineService interface {
	IndexDocument(indexName string, document interface{}) error
	Search(indexName string, query string, limit int) ([]map[string]interface{}, error)
}

type NoteRepository interface {
	CreateNote(ctx context.Context, note domain.Note) (*domain.Note, error)
	GetNoteByID(ctx context.Context, authorID, id string) (*domain.Note, error)
	UpdateNote(ctx context.Context, id string, updates domain.Note) error
	DeleteNote(ctx context.Context, id string) error
	ListNotes(ctx context.Context, filter domain.NoteFilter) ([]*domain.NoteHasTag, int, error)
	ListNotesCursor(ctx context.Context, filter domain.NoteFilter, cursor string, limit int) ([]*domain.NoteHasTag, *string, int, error)
	AttachNoteTags(ctx context.Context, noteID string, tagIDs []string) error
	DetachNoteTags(ctx context.Context, noteID string) error
}

type NoteService interface {
	CreateNote(ctx context.Context, authorID string, req domain.CreateNoteRequest) (*domain.Note, error)
	GetNote(ctx context.Context, authorID, id string) (*domain.Note, error)
	ListNotes(ctx context.Context, filter domain.NoteFilter) ([]*domain.NoteHasTag, int, error)
	ListNotesCursor(ctx context.Context, filter domain.NoteFilter, cursor string, limit int) ([]*domain.NoteHasTag, *string, int, error)
	UpdateNote(ctx context.Context, authorID, id string, req domain.UpdateNoteRequest) error
	DeleteNote(ctx context.Context, authorID, id string) error
}

type QuizRepository interface {
	CreateQuiz(ctx context.Context, quiz domain.Quiz, questions []domain.QuizQuestion) (*domain.Quiz, error)
	GetQuizByID(ctx context.Context, id string) (*domain.QuizWithQuestions, error)
	UpdateQuiz(ctx context.Context, id string, updates domain.Quiz) error
	ReplaceQuizQuestions(ctx context.Context, quizID string, questions []domain.QuizQuestion) error
	DeleteQuiz(ctx context.Context, id string) error
	ListQuizzesCursor(ctx context.Context, filter domain.QuizFilter, cursor string, limit int) ([]*domain.QuizWithCount, *string, int, error)
	CreateQuizAttempt(ctx context.Context, attempt domain.QuizAttempt) (*domain.QuizAttempt, error)
	ListQuizAttemptsCursor(ctx context.Context, quizID string, cursor string, limit int) ([]*domain.QuizAttempt, *string, int, error)
}

type QuizService interface {
	CreateQuiz(ctx context.Context, authorID string, req domain.CreateQuizRequest) (*domain.Quiz, error)
	GetQuiz(ctx context.Context, id string) (*domain.QuizWithQuestions, error)
	UpdateQuiz(ctx context.Context, id string, req domain.UpdateQuizRequest) error
	DeleteQuiz(ctx context.Context, id string) error
	ListQuizzesCursor(ctx context.Context, filter domain.QuizFilter, cursor string, limit int) ([]*domain.QuizWithCount, *string, int, error)
	SubmitAttempt(ctx context.Context, quizID string, authorID string, req domain.SubmitQuizAttemptRequest) (*domain.QuizAttemptResult, error)
	ListQuizAttemptsCursor(ctx context.Context, quizID string, cursor string, limit int) ([]*domain.QuizAttempt, *string, int, error)
	GenerateQuiz(ctx context.Context, req domain.GenerateQuizRequest) (*domain.CreateQuizRequest, error)
}

// QuizGenerator drafts a quiz (title, meta, MCQ questions) using an LLM provider.
type QuizGenerator interface {
	GenerateQuiz(ctx context.Context, req domain.GenerateQuizRequest) (*domain.CreateQuizRequest, error)
}

type FlashcardRepository interface {
	CreateDeck(ctx context.Context, deck domain.FlashcardDeck, cards []domain.FlashcardCard) (*domain.FlashcardDeck, error)
	GetDeckByID(ctx context.Context, id string) (*domain.FlashcardDeckWithCards, error)
	UpdateDeck(ctx context.Context, id string, updates domain.FlashcardDeck) error
	DeleteDeck(ctx context.Context, id string) error
	ListDecksCursor(ctx context.Context, userID string, filter domain.FlashcardDeckFilter, cursor string, limit int) ([]*domain.FlashcardDeckWithCount, *string, int, error)
	CreateCard(ctx context.Context, card domain.FlashcardCard) (*domain.FlashcardCard, error)
	GetCardByID(ctx context.Context, id string) (*domain.FlashcardCard, error)
	UpdateCard(ctx context.Context, id string, updates domain.FlashcardCard) error
	DeleteCard(ctx context.Context, id string) error
	ListDueCards(ctx context.Context, userID string, deckID string, limit int) ([]*domain.FlashcardCard, error)
	GetReview(ctx context.Context, userID string, cardID string) (*domain.FlashcardReview, error)
	UpsertReview(ctx context.Context, review domain.FlashcardReview) (*domain.FlashcardReview, error)
}

type FlashcardService interface {
	CreateDeck(ctx context.Context, authorID string, req domain.CreateFlashcardDeckRequest) (*domain.FlashcardDeck, error)
	GetDeck(ctx context.Context, id string) (*domain.FlashcardDeckWithCards, error)
	UpdateDeck(ctx context.Context, id string, req domain.UpdateFlashcardDeckRequest) error
	DeleteDeck(ctx context.Context, id string) error
	ListDecksCursor(ctx context.Context, userID string, filter domain.FlashcardDeckFilter, cursor string, limit int) ([]*domain.FlashcardDeckWithCount, *string, int, error)
	CreateCard(ctx context.Context, deckID string, req domain.CreateFlashcardCardRequest) (*domain.FlashcardCard, error)
	UpdateCard(ctx context.Context, id string, req domain.UpdateFlashcardCardRequest) error
	DeleteCard(ctx context.Context, id string) error
	ListDueCards(ctx context.Context, userID string, deckID string, limit int) ([]*domain.FlashcardCard, error)
	SubmitReview(ctx context.Context, userID string, cardID string, req domain.SubmitFlashcardReviewRequest) (*domain.FlashcardReviewResult, error)
	GenerateCards(ctx context.Context, req domain.GenerateFlashcardsRequest) (*domain.GenerateFlashcardsResult, error)
}

// FlashcardGenerator drafts a flashcard deck (title + front/back cards) using an LLM provider.
type FlashcardGenerator interface {
	GenerateFlashcards(ctx context.Context, req domain.GenerateFlashcardsRequest) (*domain.GenerateFlashcardsResult, error)
}

type AIChatRepository interface {
	CreateAIChat(ctx context.Context, chat domain.AIChat, messages []*domain.AIChatMessage) (*domain.AIChat, error)
	AppendAIChatMessages(ctx context.Context, chatID string, messages []*domain.AIChatMessage) error
	GetAIChat(ctx context.Context, userID, id string) (*domain.AIChat, error)
	ListAIChats(ctx context.Context, userID string, limit int) ([]*domain.AIChat, error)
	ListAIChatMessages(ctx context.Context, chatID string, limit int) ([]*domain.AIChatMessage, error)
	DeleteAIChat(ctx context.Context, userID, id string) error
}

// EnglishTutor replies to the last message of an English-practice chat using an LLM provider.
type EnglishTutor interface {
	Reply(ctx context.Context, mode domain.AIChatMode, level domain.AIChatLevel, history []*domain.AIChatMessage) (string, error)
}

type DrawingRepository interface {
	CreateDrawing(ctx context.Context, drawing domain.Drawing) (*domain.Drawing, error)
	GetDrawingByID(ctx context.Context, id string) (*domain.Drawing, error)
	UpdateDrawing(ctx context.Context, id string, updates domain.Drawing) error
	DeleteDrawing(ctx context.Context, id string) error
	ListDrawings(ctx context.Context, filter domain.DrawingFilter) ([]*domain.Drawing, int, error)
	ListDrawingsCursor(ctx context.Context, filter domain.DrawingFilter, cursor string, limit int) ([]*domain.Drawing, *string, int, error)
}

type DrawingService interface {
	CreateDrawing(ctx context.Context, authorID string, req domain.CreateDrawingRequest) (*domain.Drawing, error)
	GetDrawing(ctx context.Context, id string) (*domain.DrawingResponse, error)
	ListDrawings(ctx context.Context, filter domain.DrawingFilter) ([]*domain.DrawingResponse, int, error)
	ListDrawingsCursor(ctx context.Context, filter domain.DrawingFilter, cursor string, limit int) ([]*domain.DrawingResponse, *string, int, error)
	UpdateDrawing(ctx context.Context, id string, req domain.UpdateDrawingRequest) error
	DeleteDrawing(ctx context.Context, id string) error
}

type TimetableRepository interface {
	CreateTimetableEntry(ctx context.Context, entry domain.TimetableEntry) (*domain.TimetableEntry, error)
	GetTimetableEntryByID(ctx context.Context, authorID, id string) (*domain.TimetableEntry, error)
	UpdateTimetableEntry(ctx context.Context, id string, updates domain.TimetableEntry) error
	DeleteTimetableEntry(ctx context.Context, id string) error
	ListTimetableEntries(ctx context.Context, authorID string, filter domain.TimetableEntryFilter) ([]*domain.TimetableEntry, int, error)
	ListTimetableEntriesCursor(ctx context.Context, authorID string, filter domain.TimetableEntryFilter, cursor string, limit int) ([]*domain.TimetableEntry, *string, int, error)
}

type TimetableService interface {
	CreateTimetableEntry(ctx context.Context, authorID string, req domain.CreateTimetableEntryRequest) (*domain.TimetableEntry, error)
	GetTimetableEntry(ctx context.Context, authorID, id string) (*domain.TimetableEntryResponse, error)
	ListTimetableEntries(ctx context.Context, authorID string, filter domain.TimetableEntryFilter) ([]*domain.TimetableEntryResponse, int, error)
	ListTimetableEntriesCursor(ctx context.Context, authorID string, filter domain.TimetableEntryFilter, cursor string, limit int) ([]*domain.TimetableEntryResponse, *string, int, error)
	UpdateTimetableEntry(ctx context.Context, id string, req domain.UpdateTimetableEntryRequest) error
	DeleteTimetableEntry(ctx context.Context, id string) error
}

// NotificationRepository persists notification messages. Reads/updates/deletes are scoped
// by userID so one user can never touch another user's notifications.
type NotificationRepository interface {
	CreateNotification(ctx context.Context, notification domain.Notification) (*domain.Notification, error)
	GetNotificationByID(ctx context.Context, userID, id string) (*domain.Notification, error)
	UpdateNotification(ctx context.Context, userID, id string, updates domain.Notification) error
	DeleteNotification(ctx context.Context, userID, id string) error
	ListNotifications(ctx context.Context, userID string, filter domain.NotificationFilter) ([]*domain.Notification, int, error)
	ListNotificationsCursor(ctx context.Context, userID string, filter domain.NotificationFilter, cursor string, limit int) ([]*domain.Notification, *string, int, error)
}

type NotificationService interface {
	CreateNotification(ctx context.Context, userID string, req domain.CreateNotificationRequest) (*domain.NotificationResponse, error)
	GetNotification(ctx context.Context, userID, id string) (*domain.NotificationResponse, error)
	ListNotifications(ctx context.Context, userID string, filter domain.NotificationFilter) ([]*domain.NotificationResponse, int, error)
	ListNotificationsCursor(ctx context.Context, userID string, filter domain.NotificationFilter, cursor string, limit int) ([]*domain.NotificationResponse, *string, int, error)
	UpdateNotification(ctx context.Context, userID, id string, req domain.UpdateNotificationRequest) error
	DeleteNotification(ctx context.Context, userID, id string) error
}

// NotificationSettingRepository persists each user's channel preferences (one row per user).
type NotificationSettingRepository interface {
	GetNotificationSettingByUserID(ctx context.Context, userID string) (*domain.NotificationSetting, error)
	// GetNotificationSettingByChannelToken finds a setting row where the channels JSONB array
	// contains an entry for the given channel type with the given token (e.g. Zalo extend_id).
	GetNotificationSettingByChannelToken(ctx context.Context, channel domain.NotificationChannelType, token string) (*domain.NotificationSetting, error)
	UpsertNotificationSetting(ctx context.Context, setting domain.NotificationSetting) (*domain.NotificationSetting, error)
}

type NotificationSettingService interface {
	GetNotificationSetting(ctx context.Context, userID string) (*domain.NotificationSettingResponse, error)
	UpdateNotificationSetting(ctx context.Context, userID string, req domain.UpdateNotificationSettingRequest) (*domain.NotificationSettingResponse, error)
	// RequestChannelVerification generates a code the user copies into the channel's own app
	// (e.g. sends it as a Zalo message to our bot) to link that channel without a client-supplied token.
	RequestChannelVerification(ctx context.Context, userID string, req domain.CreateChannelVerificationRequest) (*domain.ChannelVerificationResponse, error)
	// VerifyChannelNotificationLinked is called by a channel's webhook handler once it receives a
	// message carrying a verification code; on success it enables that channel with the
	// sender's platform-specific ID (extendID) as the channel's token.
	VerifyChannelNotificationLinked(ctx context.Context, channel domain.NotificationChannelType, code, extendID string) error
	// UnlinkChannel disables a linked channel and clears its token.
	UnlinkChannel(ctx context.Context, userID string, channel domain.NotificationChannelType) (*domain.NotificationSettingResponse, error)
}

// NotificationChannelVerificationRepository persists pending/verified channel linking codes.
type NotificationChannelVerificationRepository interface {
	CreateChannelVerification(ctx context.Context, verification domain.NotificationChannelVerification) (*domain.NotificationChannelVerification, error)
	GetPendingChannelVerification(ctx context.Context, channel domain.NotificationChannelType, code string) (*domain.NotificationChannelVerification, error)
	MarkChannelVerificationVerified(ctx context.Context, id, extendID string) error
	ExpirePendingChannelVerifications(ctx context.Context, userID string, channel domain.NotificationChannelType) error
}

// ChatRepository persists and reads the bot<->user message log that backs the backoffice
// Chats inbox.
type ChatRepository interface {
	CreateBotChatMessage(ctx context.Context, msg domain.BotChatMessage) (*domain.BotChatMessage, error)
	// CreateInboundBotChatMessage inserts an inbound message, deduped by its Zalo message_id.
	// Returns true only when a new row was inserted (false when the message_id already existed).
	CreateInboundBotChatMessage(ctx context.Context, msg domain.BotChatMessage) (bool, error)
	ListBotChatConversations(ctx context.Context, limit, offset int) ([]*domain.BotChatConversation, int, error)
	ListBotChatMessages(ctx context.Context, chatID string, limit, offset int) ([]*domain.BotChatMessage, int, error)
}

// ZaloBotClient sends messages to and parses webhook updates from the Zalo Bot API.
type ZaloBotClient interface {
	SendMessage(chatID, text string) error
	ProcessWebhook(payload []byte, signature string) (senderID, senderName, messageID, text string, err error)
	GetSecretToken() string
	GetFieldSecretToken() string
	GetDeepLink() string
}

type TextFeedRepository interface {
	CreateTextFeed(ctx context.Context, feed domain.TextFeed) (*domain.TextFeed, error)
	GetTextFeed(ctx context.Context, id string) (*domain.TextFeed, error)
	ListTextFeeds(ctx context.Context, filter domain.TextFeedFilter) ([]*domain.TextFeed, int, error)
	UpdateTextFeed(ctx context.Context, feed domain.TextFeed) error
	DeleteTextFeed(ctx context.Context, id string) error
}

type SocialPostRepository interface {
	CreateSocialPost(ctx context.Context, post domain.SocialPost) (*domain.SocialPost, error)
	GetSocialPost(ctx context.Context, id string) (*domain.SocialPost, error)
	GetPublishedSocialPostBySlug(ctx context.Context, slug string) (*domain.SocialPost, error)
	ListSocialPosts(ctx context.Context, filter domain.SocialPostFilter) ([]*domain.SocialPost, int, error)
	UpdateSocialPost(ctx context.Context, post domain.SocialPost) error
	DeleteSocialPost(ctx context.Context, id string) error
}
