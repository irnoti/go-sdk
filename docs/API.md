# all services: API reference

Generated from the irnoti API reference. Every call is a thin wrapper over one HTTP endpoint (`https://api.irnoti.com/v1` + path). *Scope* is the API-key scope the call needs; *sandbox* means an `irn_test_…` key works.

## sms

| Call | HTTP | Scope | Sandbox | What it does |
|---|---|---|---|---|
| `c.SMS.Sos(ctx, &SMSSosParams{…})` | `POST /sms/sos` | `sms.send` | — | ارسال تضمین‌شده (SOS) |
| `c.SMS.Send(ctx, &SMSSendParams{…})` | `POST /sms/send` | `sms.send` | yes | ارسال پیامک |
| `c.SMS.Quote(ctx, &SMSQuoteParams{…})` | `POST /sms/quote` | `sms.read` | yes | برآورد هزینه |
| `c.SMS.Pattern(ctx, &SMSPatternParams{…})` | `POST /sms/pattern` | `sms.send` | yes | ارسال پترن (قالب) |
| `c.SMS.ListMessages(ctx, &SMSListMessagesParams{…})` | `GET /sms/messages` | `sms.read` | yes | فهرست پیام‌ها |
| `c.SMS.GetMessage(ctx, id)` | `GET /sms/messages/{id}` | `sms.read` | yes | جزئیات یک پیام |
| `c.SMS.ListLines(ctx)` | `GET /sms/lines` | `sms.read` | — | خطوط من |
| `c.SMS.Scheduled(ctx)` | `GET /sms/scheduled` | `sms.read` | — | ارسال‌های زمان‌بندی‌شده و تدریجی |
| `c.SMS.CancelBatch(ctx, id)` | `POST /sms/batches/{id}/cancel` | `sms.send` | — | لغو دستهٔ زمان‌بندی‌شده |
| `c.SMS.BatchPause(ctx, id)` | `POST /sms/batches/{id}/pause` | `sms.send` | — | توقف ارسال تدریجی |
| `c.SMS.BatchResume(ctx, id)` | `POST /sms/batches/{id}/resume` | `sms.send` | — | ادامهٔ ارسال تدریجی |
| `c.SMS.Check(ctx, id)` | `POST /sms/messages/{id}/check` | `sms.read` | — | استعلام فوری وضعیت تحویل |

## phonebook

| Call | HTTP | Scope | Sandbox | What it does |
|---|---|---|---|---|
| `c.Phonebook.ListGroups(ctx)` | `GET /phonebook/groups` | `phonebook.read` | — | گروه‌های دفترچه تلفن |
| `c.Phonebook.CreateGroup(ctx, &PhonebookCreateGroupParams{…})` | `POST /phonebook/groups` | `phonebook.write` | — | ساخت گروه |
| `c.Phonebook.AddContacts(ctx, id, &PhonebookAddContactsParams{…})` | `POST /phonebook/groups/{id}/contacts` | `phonebook.write` | — | افزودن مخاطب |
| `c.Phonebook.GetGroup(ctx, id)` | `GET /phonebook/groups/{id}` | `phonebook.read` | — | جزئیات گروه |
| `c.Phonebook.UpdateGroup(ctx, id, &PhonebookUpdateGroupParams{…})` | `PATCH /phonebook/groups/{id}` | `phonebook.write` | — | ویرایش گروه |
| `c.Phonebook.DeleteGroup(ctx, id)` | `DELETE /phonebook/groups/{id}` | `phonebook.write` | — | حذف گروه |
| `c.Phonebook.ListGroupContacts(ctx, id, &PhonebookListGroupContactsParams{…})` | `GET /phonebook/groups/{id}/contacts` | `phonebook.read` | — | مخاطبین یک گروه |
| `c.Phonebook.ImportContacts(ctx, id, &PhonebookImportContactsParams{…})` | `POST /phonebook/groups/{id}/import` | `phonebook.write` | — | درون‌ریزی مخاطب از فایل |
| `c.Phonebook.AddGroupMembers(ctx, id, &PhonebookAddGroupMembersParams{…})` | `POST /phonebook/groups/{id}/members` | `phonebook.write` | — | افزودن مخاطب موجود به گروه |
| `c.Phonebook.RemoveGroupMember(ctx, id, contactId)` | `DELETE /phonebook/groups/{id}/contacts/{contactId}` | `phonebook.write` | — | خروج یک مخاطب از گروه |
| `c.Phonebook.RemoveGroupMembers(ctx, id, &PhonebookRemoveGroupMembersParams{…})` | `POST /phonebook/groups/{id}/members/remove` | `phonebook.write` | — | خروج چند مخاطب از گروه |
| `c.Phonebook.ListContacts(ctx, &PhonebookListContactsParams{…})` | `GET /phonebook/contacts` | `phonebook.read` | — | همهٔ مخاطبان |
| `c.Phonebook.CreateContact(ctx, &PhonebookCreateContactParams{…})` | `POST /phonebook/contacts` | `phonebook.write` | — | ساخت مخاطب |
| `c.Phonebook.DeleteContacts(ctx, &PhonebookDeleteContactsParams{…})` | `POST /phonebook/contacts/delete` | `phonebook.write` | — | حذف گروهی مخاطبان |
| `c.Phonebook.UpdateContact(ctx, id, &PhonebookUpdateContactParams{…})` | `PATCH /phonebook/contacts/{id}` | `phonebook.write` | — | ویرایش مخاطب |
| `c.Phonebook.DeleteContact(ctx, id)` | `DELETE /phonebook/contacts/{id}` | `phonebook.write` | — | حذف مخاطب |

## broker

| Call | HTTP | Scope | Sandbox | What it does |
|---|---|---|---|---|
| `c.Broker.List(ctx)` | `GET /broker/bots` | `broker.read` | — | فهرست سرویس‌ها |
| `c.Broker.Get(ctx, id)` | `GET /broker/bots/{id}` | `broker.read` | — | مشاهدهٔ یک ربات |
| `c.Broker.Create(ctx, &BrokerCreateParams{…})` | `POST /broker/bots` | `broker.write` | — | ثبت سرویس |
| `c.Broker.Rename(ctx, id, &BrokerRenameParams{…})` | `PATCH /broker/bots/{id}` | `broker.write` | — | ویرایش نام |
| `c.Broker.ReplaceToken(ctx, id, &BrokerReplaceTokenParams{…})` | `PUT /broker/bots/{id}/token` | `broker.write` | — | تعویض توکن |
| `c.Broker.Rotate(ctx, id)` | `POST /broker/bots/{id}/rotate` | `broker.write` | — | لینک جدید |
| `c.Broker.Delete(ctx, id)` | `DELETE /broker/bots/{id}` | `broker.write` | — | حذف ربات |
| `c.Broker.Request(ctx, id, &BrokerRequestParams{…})` | `POST /broker/bots/{id}/request` | `broker.request` | — | ارسال درخواست به تلگرام |
| `c.Broker.GetUpdates(ctx, id, &BrokerGetUpdatesParams{…})` | `POST /broker/bots/{id}/updates` | `broker.request` | — | دریافت درخواست‌ها (Polling) |
| `c.Broker.GetWebhook(ctx, id)` | `GET /broker/bots/{id}/webhook` | `broker.read` | — | وضعیت وب‌هوک |
| `c.Broker.SetWebhook(ctx, id, &BrokerSetWebhookParams{…})` | `PUT /broker/bots/{id}/webhook` | `broker.write` | — | تنظیم آدرس بازگشتی (وب‌هوک) |
| `c.Broker.DeleteWebhook(ctx, id)` | `DELETE /broker/bots/{id}/webhook` | `broker.write` | — | حذف وب‌هوک |
| `c.Broker.Move(ctx, id, &BrokerMoveParams{…})` | `POST /broker/bots/{id}/move` | `broker.write` | — | انتقال ربات به پروژه |

## wallet

| Call | HTTP | Scope | Sandbox | What it does |
|---|---|---|---|---|
| `c.Wallet.Get(ctx)` | `GET /wallet` | `wallet.read` | — | اعتبار |
| `c.Wallet.Transactions(ctx, &WalletTransactionsParams{…})` | `GET /wallet/transactions` | `wallet.read` | — | تراکنش‌های کیف پول |

## email

| Call | HTTP | Scope | Sandbox | What it does |
|---|---|---|---|---|
| `c.Email.Send(ctx, &EmailSendParams{…})` | `POST /email/send` | `email.send` | — | ارسال ایمیل |
| `c.Email.GetStatus(ctx, id)` | `GET /email/outbound/{id}` | `email.read` | — | وضعیت و رویدادهای یک ایمیل |
| `c.Email.ListOutbound(ctx, &EmailListOutboundParams{…})` | `GET /email/outbound` | `email.read` | — | فهرست ایمیل‌های ارسالی |
| `c.Email.Cancel(ctx, id)` | `POST /email/outbound/{id}/cancel` | `email.send` | — | لغو ایمیل زمان‌بندی‌شده |
| `c.Email.Otp(ctx, &EmailOtpParams{…})` | `GET /email/otp` | `email.read` | — | آخرین کدهای تأیید در صندوق |
| `c.Email.OtpWait(ctx, &EmailOtpWaitParams{…})` | `GET /email/otp/wait` | `email.read` | — | انتظار برای کد تأیید جدید |
| `c.Email.ListMessages(ctx, &EmailListMessagesParams{…})` | `GET /email/messages` | `email.read` | — | فهرست نامه‌های دریافتی |
| `c.Email.GetMessage(ctx, id, &EmailGetMessageParams{…})` | `GET /email/messages/{id}` | `email.read` | — | خواندن یک نامه |
| `c.Email.MessageActions(ctx, &EmailMessageActionsParams{…})` | `POST /email/messages/actions` | `email.manage` | — | عملیات روی نامه‌ها |
| `c.Email.ListDomains(ctx)` | `GET /email/domains` | `email.read` | — | فهرست دامنه‌ها |
| `c.Email.AddDomain(ctx, &EmailAddDomainParams{…})` | `POST /email/domains` | `email.manage` | — | افزودن دامنه |
| `c.Email.CheckDomain(ctx, id)` | `POST /email/domains/{id}/check` | `email.manage` | — | بررسی رکوردهای DNS |
| `c.Email.CreateMailbox(ctx, &EmailCreateMailboxParams{…})` | `POST /email/mailboxes` | `email.manage` | — | ساخت صندوق سازمانی |
| `c.Email.PutTemplate(ctx, &EmailPutTemplateParams{…})` | `PUT /email/templates` | `email.manage` | — | ساخت یا بروزرسانی قالب |
| `c.Email.AddSuppression(ctx, &EmailAddSuppressionParams{…})` | `POST /email/suppressions` | `email.manage` | — | افزودن به فهرست ممنوعه |
| `c.Email.Me(ctx)` | `GET /email/me` | `email.read` | — | وضعیت اشتراک و مصرف ایمیل |
| `c.Email.Info(ctx)` | `GET /email/info` | `email.read` | — | نشانی SMTP و رویدادهای وب‌هوک |
| `c.Email.Report(ctx, &EmailReportParams{…})` | `GET /email/report` | `email.read` | — | گزارش مصرف و کیفیت ارسال |
| `c.Email.OutboundCSV(ctx, &EmailOutboundCSVParams{…})` | `GET /email/outbound.csv` | `email.read` | — | خروجی CSV ارسال‌ها |
| `c.Email.Counts(ctx, &EmailCountsParams{…})` | `GET /email/counts` | `email.read` | — | تعداد خوانده‌نشده‌ها |
| `c.Email.Thread(ctx, threadId)` | `GET /email/threads/{threadId}` | `email.read` | — | رشتهٔ گفتگو |
| `c.Email.Check(ctx, &EmailCheckParams{…})` | `POST /email/check` | `email.send` | — | اسپم‌سنج پیش از ارسال |
| `c.Email.CheckSender(ctx, id)` | `POST /email/messages/{id}/check-sender` | `email.read` | — | بررسی اصالت فرستنده |
| `c.Email.SaveDraft(ctx, &EmailSaveDraftParams{…})` | `POST /email/drafts` | `email.manage` | — | ذخیرهٔ پیش‌نویس |
| `c.Email.EmptyFolder(ctx, &EmailEmptyFolderParams{…})` | `POST /email/messages/empty` | `email.manage` | — | خالی‌کردن سطل زباله یا هرزنامه |
| `c.Email.Sync(ctx, &EmailSyncParams{…})` | `POST /email/sync` | `email.read` | — | همگام‌سازی فوری صندوق |
| `c.Email.ListMailboxes(ctx)` | `GET /email/mailboxes` | `email.read` | — | فهرست صندوق‌ها |
| `c.Email.MailboxSettings(ctx, id)` | `GET /email/mailboxes/{id}/settings` | `email.read` | — | تنظیمات اتصال نرم‌افزار ایمیل |
| `c.Email.UpdateMailbox(ctx, id, &EmailUpdateMailboxParams{…})` | `PATCH /email/mailboxes/{id}` | `email.manage` | — | ویرایش صندوق |
| `c.Email.ResetMailboxPassword(ctx, id, &EmailResetMailboxPasswordParams{…})` | `POST /email/mailboxes/{id}/password` | `email.manage` | — | رمز جدید صندوق |
| `c.Email.DeleteMailbox(ctx, id)` | `DELETE /email/mailboxes/{id}` | `email.manage` | — | حذف صندوق |
| `c.Email.GetDomain(ctx, id)` | `GET /email/domains/{id}` | `email.read` | — | جزئیات دامنه و رکوردهای DNS |
| `c.Email.SetCatchAll(ctx, id, &EmailSetCatchAllParams{…})` | `PUT /email/domains/{id}/catch-all` | `email.manage` | — | تنظیم Catch-all |
| `c.Email.DeleteDomain(ctx, id)` | `DELETE /email/domains/{id}` | `email.manage` | — | حذف دامنه |
| `c.Email.ListAliases(ctx, id)` | `GET /email/domains/{id}/aliases` | `email.read` | — | فهرست نام‌های مستعار |
| `c.Email.AddAlias(ctx, id, &EmailAddAliasParams{…})` | `POST /email/domains/{id}/aliases` | `email.manage` | — | افزودن نام مستعار |
| `c.Email.UpdateAlias(ctx, id, &EmailUpdateAliasParams{…})` | `PATCH /email/aliases/{id}` | `email.manage` | — | ویرایش مقصدهای نام مستعار |
| `c.Email.DeleteAlias(ctx, id)` | `DELETE /email/aliases/{id}` | `email.manage` | — | حذف نام مستعار |
| `c.Email.ListContacts(ctx, &EmailListContactsParams{…})` | `GET /email/contacts` | `email.read` | — | فهرست مخاطبین |
| `c.Email.AddContact(ctx, &EmailAddContactParams{…})` | `POST /email/contacts` | `email.manage` | — | افزودن مخاطب |
| `c.Email.UpdateContact(ctx, id, &EmailUpdateContactParams{…})` | `PATCH /email/contacts/{id}` | `email.manage` | — | ویرایش مخاطب |
| `c.Email.DeleteContact(ctx, id)` | `DELETE /email/contacts/{id}` | `email.manage` | — | حذف مخاطب |
| `c.Email.ContactsCSV(ctx)` | `GET /email/contacts.csv` | `email.read` | — | خروجی CSV مخاطبین |
| `c.Email.ImportContactsCSV(ctx, &EmailImportContactsCSVParams{…})` | `POST /email/contacts/import/csv` | `email.manage` | — | ورود مخاطبین از CSV |
| `c.Email.ImportContactsVcard(ctx, &EmailImportContactsVcardParams{…})` | `POST /email/contacts/import/vcard` | `email.manage` | — | ورود مخاطبین از vCard |
| `c.Email.ListLabels(ctx)` | `GET /email/labels` | `email.read` | — | فهرست برچسب‌ها |
| `c.Email.AddLabel(ctx, &EmailAddLabelParams{…})` | `POST /email/labels` | `email.manage` | — | ساخت برچسب |
| `c.Email.UpdateLabel(ctx, id, &EmailUpdateLabelParams{…})` | `PATCH /email/labels/{id}` | `email.manage` | — | ویرایش برچسب |
| `c.Email.DeleteLabel(ctx, id)` | `DELETE /email/labels/{id}` | `email.manage` | — | حذف برچسب |
| `c.Email.ListRules(ctx)` | `GET /email/rules` | `email.read` | — | فهرست قوانین |
| `c.Email.AddRule(ctx, &EmailAddRuleParams{…})` | `POST /email/rules` | `email.manage` | — | ساخت قانون |
| `c.Email.UpdateRule(ctx, id, &EmailUpdateRuleParams{…})` | `PATCH /email/rules/{id}` | `email.manage` | — | ویرایش قانون |
| `c.Email.DeleteRule(ctx, id)` | `DELETE /email/rules/{id}` | `email.manage` | — | حذف قانون |
| `c.Email.ListTemplates(ctx)` | `GET /email/templates` | `email.read` | — | فهرست قالب‌ها |
| `c.Email.DeleteTemplate(ctx, id)` | `DELETE /email/templates/{id}` | `email.manage` | — | حذف قالب |
| `c.Email.ListSuppressions(ctx)` | `GET /email/suppressions` | `email.read` | — | فهرست ممنوعه |
| `c.Email.RemoveSuppression(ctx, &EmailRemoveSuppressionParams{…})` | `DELETE /email/suppressions` | `email.manage` | — | خارج‌کردن از فهرست ممنوعه |
| `c.Email.ListOtpRelays(ctx)` | `GET /email/otp-relays` | `email.read` | — | فهرست بازارسال کد تأیید |
| `c.Email.AddOtpRelay(ctx, &EmailAddOtpRelayParams{…})` | `POST /email/otp-relays` | `email.manage` | — | ساخت بازارسال کد تأیید |
| `c.Email.VerifyOtpRelay(ctx, id, &EmailVerifyOtpRelayParams{…})` | `POST /email/otp-relays/{id}/verify` | `email.manage` | — | تأیید مقصد بازارسال |
| `c.Email.ResendOtpRelay(ctx, id)` | `POST /email/otp-relays/{id}/resend` | `email.manage` | — | ارسال دوباره کد تأیید مقصد |
| `c.Email.TestOtpRelay(ctx, id)` | `POST /email/otp-relays/{id}/test` | `email.manage` | — | ارسال آزمایشی |
| `c.Email.ToggleOtpRelay(ctx, id, &EmailToggleOtpRelayParams{…})` | `PATCH /email/otp-relays/{id}` | `email.manage` | — | روشن یا خاموش کردن بازارسال |
| `c.Email.DeleteOtpRelay(ctx, id)` | `DELETE /email/otp-relays/{id}` | `email.manage` | — | حذف بازارسال |
| `c.Email.SenderIcon(ctx, domain)` | `GET /email/sender-icon/{domain}` | `email.read` | — | آیکن فرستنده |

## tts

| Call | HTTP | Scope | Sandbox | What it does |
|---|---|---|---|---|
| `c.TTS.GetSay(ctx, &TTSGetSayParams{…})` | `GET /tts/say` | `tts.say` | yes | تبدیل متن به گفتار (GET) |
| `c.TTS.SayPost(ctx, &TTSSayPostParams{…})` | `POST /tts/say` | `tts.say` | yes | تبدیل متن به گفتار (POST) |
| `c.TTS.Info(ctx)` | `GET /public/tts/info` | — | — | صداها، قالب‌ها و تعرفهٔ TTS |

## ai

| Call | HTTP | Scope | Sandbox | What it does |
|---|---|---|---|---|
| `c.AI.Models(ctx)` | `GET /ai/models` | `ai.read` | — | فهرست مدل‌های هوش مصنوعی |
| `c.AI.Balance(ctx)` | `GET /ai/balance` | `ai.read` | — | موجودی اعتبار هوش مصنوعی |
| `c.AI.Chat(ctx, &AIChatParams{…})` | `POST /ai/chat/completions` | `ai.chat` | — | گفتگو با مدل (Chat Completions) |
| `c.AI.Images(ctx, &AIImagesParams{…})` | `POST /ai/images/generations` | `ai.image` | — | ساخت تصویر |
| `c.AI.Embeddings(ctx, &AIEmbeddingsParams{…})` | `POST /ai/embeddings` | `ai.embed` | — | بردار معنایی (Embedding) |
| `c.AI.Moderations(ctx, &AIModerationsParams{…})` | `POST /ai/moderations` | `ai.moderate` | — | پایش محتوا (Moderation) |
| `c.AI.Transcriptions(ctx, &AITranscriptionsParams{…})` | `POST /ai/audio/transcriptions` | `ai.stt` | — | تبدیل گفتار به متن |
| `c.AI.Decisions(ctx, &AIDecisionsParams{…})` | `POST /ai/decisions` | `ai.decide` | — | تصمیم‌گیری (پرسش نوع‌دار) |
| `c.AI.Rerank(ctx, &AIRerankParams{…})` | `POST /ai/rerank` | `ai.rerank` | — | مرتب‌سازی بر اساس ربط (Rerank) |
| `c.AI.Audio(ctx, &AIAudioParams{…})` | `POST /ai/audio/generations` | `ai.audio` | — | ساخت موسیقی و افکت صوتی |

## video

| Call | HTTP | Scope | Sandbox | What it does |
|---|---|---|---|---|
| `c.Video.Models(ctx)` | `GET /video/models` | `video.read` | — | فهرست مدل‌های ویدئو |
| `c.Video.Create(ctx, &VideoCreateParams{…})` | `POST /video/jobs` | `video.create` | — | ثبت درخواست ساخت ویدئو |
| `c.Video.List(ctx, &VideoListParams{…})` | `GET /video/jobs` | `video.read` | — | فهرست ویدئوها |
| `c.Video.Get(ctx, id)` | `GET /video/jobs/{id}` | `video.read` | — | وضعیت یک ویدئو |
| `c.Video.Cancel(ctx, id)` | `POST /video/jobs/{id}/cancel` | `video.create` | — | لغو ساخت ویدئو |
| `c.Video.File(ctx, id)` | `GET /video/jobs/{id}/file` | `video.read` | — | دریافت فایل ویدئو |

## verify

| Call | HTTP | Scope | Sandbox | What it does |
|---|---|---|---|---|
| `c.Verify.Info(ctx)` | `GET /verify/info` | `verify.read` | — | قیمت هر تأیید |
| `c.Verify.Create(ctx, &VerifyCreateParams{…})` | `POST /verify/sessions` | `verify.send` | yes | شروع نشست تأیید |
| `c.Verify.List(ctx, &VerifyListParams{…})` | `GET /verify/sessions` | `verify.read` | — | فهرست نشست‌های تأیید |
| `c.Verify.Get(ctx, id)` | `GET /verify/sessions/{id}` | `verify.read` | — | وضعیت یک نشست |
| `c.Verify.Cancel(ctx, id)` | `POST /verify/sessions/{id}/cancel` | `verify.send` | — | لغو نشست |
| `c.Verify.Stats(ctx)` | `GET /verify/stats` | `verify.read` | — | آمار تأیید |
| `c.Verify.PublicInfo(ctx, token)` | `GET /verify/{token}` | — | — | اطلاعات صفحهٔ تأیید |
| `c.Verify.PublicConfirm(ctx, token, &VerifyPublicConfirmParams{…})` | `POST /verify/{token}/confirm` | — | — | تأیید نشست با کاربر |
| `c.Verify.PublicResend(ctx, token)` | `POST /verify/{token}/resend` | — | — | ارسال دوبارهٔ کد |

## services

| Call | HTTP | Scope | Sandbox | What it does |
|---|---|---|---|---|
| `c.Services.Availability(ctx)` | `GET /services/availability` | `sms.read` | — | سرویس‌های فعال |
| `c.Services.Prices(ctx)` | `GET /services/prices` | `sms.read` | — | تعرفهٔ سرویس‌ها |
| `c.Services.IntlRates(ctx)` | `GET /services/international/rates` | `sms.read` | — | نرخ پیامک بین‌المللی |
| `c.Services.Voicefiles(ctx)` | `GET /services/voicefile/files` | `sms.read` | — | پیام‌های صوتی آماده |
| `c.Services.SmartApps(ctx)` | `GET /services/smart/apps` | `sms.read` | — | اپ‌های اعلان برای ارسال هوشمند |
| `c.Services.Route(ctx, product)` | `GET /services/{product}/route` | `sms.read` | — | خط ارسال سرویس |
| `c.Services.Audience(ctx, product)` | `GET /services/{product}/audience` | `sms.read` | — | تعداد مخاطب موجود |
| `c.Services.Quote(ctx, product, &ServicesQuoteParams{…})` | `POST /services/{product}/quote` | `sms.read` | — | برآورد قیمت سفارش |
| `c.Services.Create(ctx, product, &ServicesCreateParams{…})` | `POST /services/{product}` | `sms.send` | — | ثبت سفارش سرویس |
| `c.Services.List(ctx, product)` | `GET /services/{product}` | `sms.read` | — | سفارش‌های یک سرویس |
| `c.Services.Get(ctx, product, id)` | `GET /services/{product}/{id}` | `sms.read` | — | جزئیات سفارش |
| `c.Services.Refresh(ctx, product, id)` | `POST /services/{product}/{id}/refresh` | `sms.read` | — | به‌روزرسانی وضعیت سفارش |
| `c.Services.Cancel(ctx, product, id)` | `POST /services/{product}/{id}/cancel` | `sms.send` | — | لغو سفارش |

## voip

| Call | HTTP | Scope | Sandbox | What it does |
|---|---|---|---|---|
| `c.Voip.Price(ctx)` | `GET /voip/price` | `sms.read` | — | تعرفهٔ تماس |
| `c.Voip.Call(ctx, &VoipCallParams{…})` | `POST /voip/calls` | `sms.send` | — | برقراری تماس (Click-to-Call) |
| `c.Voip.Calls(ctx, &VoipCallsParams{…})` | `GET /voip/calls` | `sms.read` | — | تاریخچهٔ تماس‌ها |
| `c.Voip.Otp(ctx)` | `POST /voip/otp` | `sms.send` | — | کد تأیید صوتی |
| `c.Voip.Live(ctx)` | `GET /voip/live` | `sms.read` | — | تماس‌های زنده |

## linkTracker

| Call | HTTP | Scope | Sandbox | What it does |
|---|---|---|---|---|
| `c.LinkTracker.Send(ctx, &LinkTrackerSendParams{…})` | `POST /link-tracker/send` | `sms.send` | — | ارسال با لینک کوتاه ردیابی‌شده |
| `c.LinkTracker.Holdouts(ctx)` | `GET /link-tracker/holdouts` | `sms.read` | — | آزمون‌های در انتظار تصمیم |
| `c.LinkTracker.HoldoutNow(ctx, id)` | `POST /link-tracker/holdouts/{id}/send-now` | `sms.send` | — | تعیین فوری برندهٔ آزمون |
| `c.LinkTracker.Campaigns(ctx)` | `GET /link-tracker/campaigns` | `sms.read` | — | کمپین‌های لینک‌دار |
| `c.LinkTracker.Campaign(ctx, batchId)` | `GET /link-tracker/campaigns/{batchId}` | `sms.read` | — | گزارش کمپین لینک‌دار |

## numberBanks

| Call | HTTP | Scope | Sandbox | What it does |
|---|---|---|---|---|
| `c.NumberBanks.List(ctx)` | `GET /number-banks` | `sms.read` | — | فهرست بانک‌های شماره |
| `c.NumberBanks.Facets(ctx, id)` | `GET /number-banks/{id}/facets` | `sms.read` | — | فیلترهای بانک |
| `c.NumberBanks.Quote(ctx, &NumberBanksQuoteParams{…})` | `POST /number-banks/quote` | `sms.read` | — | برآورد هزینهٔ ارسال از بانک |
| `c.NumberBanks.Send(ctx, &NumberBanksSendParams{…})` | `POST /number-banks/send` | `sms.send` | — | ارسال به شماره‌های بانک |

## projectSms

| Call | HTTP | Scope | Sandbox | What it does |
|---|---|---|---|---|
| `c.ProjectSMS.Send(ctx, &ProjectSMSSendParams{…})` | `POST /project-sms/send` | `project.sms.send` | — | ارسال پیامک پروژه |
| `c.ProjectSMS.Pattern(ctx, &ProjectSMSPatternParams{…})` | `POST /project-sms/pattern` | `project.sms.send` | — | ارسال پترن پروژه |
| `c.ProjectSMS.Quote(ctx, &ProjectSMSQuoteParams{…})` | `POST /project-sms/quote` | `project.sms.read` | — | برآورد هزینهٔ پیامک پروژه |
| `c.ProjectSMS.Messages(ctx, &ProjectSMSMessagesParams{…})` | `GET /project-sms/messages` | `project.sms.read` | — | پیام‌های پروژه |
| `c.ProjectSMS.Usage(ctx, &ProjectSMSUsageParams{…})` | `GET /project-sms/usage` | `project.sms.read` | — | مصرف بستهٔ پروژه |

## bots

| Call | HTTP | Scope | Sandbox | What it does |
|---|---|---|---|---|
| `c.Bots.Info(ctx)` | `GET /botbuilder/info` | `bot.read` | — | اطلاعات ربات‌ساز |
| `c.Bots.List(ctx, &BotsListParams{…})` | `GET /botbuilder/bots` | `bot.read` | — | فهرست ربات‌ها |
| `c.Bots.Get(ctx, id)` | `GET /botbuilder/bots/{id}` | `bot.read` | — | جزئیات ربات |
| `c.Bots.Customers(ctx, id, &BotsCustomersParams{…})` | `GET /botbuilder/bots/{id}/customers` | `bot.read` | — | مشتریان ربات |
| `c.Bots.Subscribers(ctx, id, &BotsSubscribersParams{…})` | `GET /botbuilder/bots/{id}/subscribers` | `bot.read` | — | مشترکین ربات |
| `c.Bots.Messages(ctx, id, &BotsMessagesParams{…})` | `GET /botbuilder/bots/{id}/messages` | `bot.read` | — | پیام‌های ارسالی ربات |
| `c.Bots.Stats(ctx, id)` | `GET /botbuilder/bots/{id}/stats` | `bot.read` | — | آمار ارسال ربات |
| `c.Bots.ShopOrders(ctx, id, &BotsShopOrdersParams{…})` | `GET /botbuilder/bots/{id}/shop/orders` | `bot.read` | — | سفارش‌های فروشگاه ربات |
| `c.Bots.ShopStats(ctx, id)` | `GET /botbuilder/bots/{id}/shop/stats` | `bot.read` | — | آمار فروشگاه ربات |
| `c.Bots.Send(ctx, id, &BotsSendParams{…})` | `POST /botbuilder/bots/{id}/send` | `bot.send` | — | ارسال پیام از ربات |
| `c.Bots.Otp(ctx, id, &BotsOtpParams{…})` | `POST /botbuilder/bots/{id}/otp` | `bot.send` | — | ارسال کد تأیید از ربات |

## push

| Call | HTTP | Scope | Sandbox | What it does |
|---|---|---|---|---|
| `c.Push.ListApps(ctx, &PushListAppsParams{…})` | `GET /sdk-apps` | `broker.read` | — | فهرست اپ‌های پوش |
| `c.Push.GetApp(ctx, id)` | `GET /sdk-apps/{id}` | `broker.read` | — | جزئیات اپ پوش |
| `c.Push.CreateApp(ctx, &PushCreateAppParams{…})` | `POST /sdk-apps` | `broker.write` | — | ساخت اپ پوش |
| `c.Push.UpdateApp(ctx, id, &PushUpdateAppParams{…})` | `PATCH /sdk-apps/{id}` | `broker.write` | — | ویرایش اپ پوش |
| `c.Push.AppCredential(ctx, id, &PushAppCredentialParams{…})` | `PUT /sdk-apps/{id}/credential` | `broker.write` | — | جایگزینی اعتبارنامهٔ Firebase |
| `c.Push.RotateApp(ctx, id)` | `POST /sdk-apps/{id}/rotate-key` | `broker.write` | — | چرخش کلید عمومی |
| `c.Push.MoveApp(ctx, id, &PushMoveAppParams{…})` | `POST /sdk-apps/{id}/move` | `broker.write` | — | انتقال اپ به پروژه |
| `c.Push.DeleteApp(ctx, id)` | `DELETE /sdk-apps/{id}` | `broker.write` | — | حذف اپ پوش |
| `c.Push.ListDevices(ctx, id, &PushListDevicesParams{…})` | `GET /sdk-apps/{id}/devices` | `broker.read` | — | دستگاه‌های اپ |
| `c.Push.Device(ctx, id, deviceId)` | `GET /sdk-apps/{id}/devices/{deviceId}` | `broker.read` | — | جزئیات دستگاه |
| `c.Push.DeleteDevice(ctx, id, deviceId)` | `DELETE /sdk-apps/{id}/devices/{deviceId}` | `broker.write` | — | حذف دستگاه |
| `c.Push.ContactLookup(ctx, id, &PushContactLookupParams{…})` | `GET /sdk-apps/{id}/contacts` | `broker.write` | — | جست‌وجوی مخاطب برای اتصال |
| `c.Push.DeviceLink(ctx, id, deviceId, &PushDeviceLinkParams{…})` | `PUT /sdk-apps/{id}/devices/{deviceId}/contact` | `broker.write` | — | اتصال دستگاه به مخاطب |
| `c.Push.DeviceUnlink(ctx, id, deviceId)` | `DELETE /sdk-apps/{id}/devices/{deviceId}/contact` | `broker.write` | — | جدا کردن دستگاه از مخاطب |
| `c.Push.Send(ctx, id, &PushSendParams{…})` | `POST /sdk-apps/{id}/send` | `broker.write` | — | ارسال پوش |
| `c.Push.CancelMessage(ctx, id, messageId)` | `POST /sdk-apps/{id}/messages/{messageId}/cancel` | `broker.write` | — | لغو پوش زمان‌بندی‌شده |
| `c.Push.ListMessages(ctx, id, &PushListMessagesParams{…})` | `GET /sdk-apps/{id}/messages` | `broker.read` | — | پوش‌های ارسالی |
| `c.Push.MessageStats(ctx, id, messageId)` | `GET /sdk-apps/{id}/messages/{messageId}/stats` | `broker.read` | — | آمار یک پوش |
| `c.Push.MessagesCSV(ctx, id)` | `GET /sdk-apps/{id}/messages/export.csv` | `broker.read` | — | خروجی CSV پوش‌ها |
| `c.Push.Analytics(ctx, id, &PushAnalyticsParams{…})` | `GET /sdk-apps/{id}/analytics` | `broker.read` | — | تحلیل اپ |
| `c.Push.Insights(ctx, id, &PushInsightsParams{…})` | `GET /sdk-apps/{id}/insights` | `broker.read` | — | بینش رفتار کاربران |
| `c.Push.Transports(ctx, id)` | `GET /sdk-apps/{id}/transports` | `broker.read` | — | وضعیت کانال‌های ارسال |
| `c.Push.SetApns(ctx, id, &PushSetApnsParams{…})` | `PUT /sdk-apps/{id}/apns` | `broker.write` | — | تنظیم APNs مستقیم |
| `c.Push.DeleteApns(ctx, id)` | `DELETE /sdk-apps/{id}/apns` | `broker.write` | — | حذف APNs |
| `c.Push.SetWebpush(ctx, id, &PushSetWebpushParams{…})` | `POST /sdk-apps/{id}/webpush` | `broker.write` | — | فعال‌سازی وب‌پوش |
| `c.Push.DeleteWebpush(ctx, id)` | `DELETE /sdk-apps/{id}/webpush` | `broker.write` | — | حذف وب‌پوش |
| `c.Push.ListAutomations(ctx, id)` | `GET /sdk-apps/{id}/automations` | `broker.read` | — | اتوماسیون‌های پوش |
| `c.Push.CreateAutomation(ctx, id, &PushCreateAutomationParams{…})` | `POST /sdk-apps/{id}/automations` | `broker.write` | — | ساخت اتوماسیون پوش |
| `c.Push.UpdateAutomation(ctx, id, aid, &PushUpdateAutomationParams{…})` | `PATCH /sdk-apps/{id}/automations/{aid}` | `broker.write` | — | ویرایش اتوماسیون |
| `c.Push.DeleteAutomation(ctx, id, aid)` | `DELETE /sdk-apps/{id}/automations/{aid}` | `broker.write` | — | حذف اتوماسیون |
| `c.Push.AutomationRuns(ctx, id, aid)` | `GET /sdk-apps/{id}/automations/{aid}/runs` | `broker.read` | — | اجراهای اتوماسیون |
| `c.Push.ListForms(ctx, id)` | `GET /sdk-apps/{id}/forms` | `broker.read` | — | فرم‌های اپ |
| `c.Push.CreateForm(ctx, id, &PushCreateFormParams{…})` | `POST /sdk-apps/{id}/forms` | `broker.write` | — | ساخت فرم |
| `c.Push.UpdateForm(ctx, id, fid, &PushUpdateFormParams{…})` | `PATCH /sdk-apps/{id}/forms/{fid}` | `broker.write` | — | ویرایش فرم |
| `c.Push.DeleteForm(ctx, id, fid)` | `DELETE /sdk-apps/{id}/forms/{fid}` | `broker.write` | — | حذف فرم |
| `c.Push.FormStats(ctx, id, fid, &PushFormStatsParams{…})` | `GET /sdk-apps/{id}/forms/{fid}/stats` | `broker.read` | — | آمار فرم |
| `c.Push.ListFeeds(ctx, id)` | `GET /sdk-apps/{id}/feeds` | `broker.read` | — | فیدهای خودکار |
| `c.Push.CreateFeed(ctx, id, &PushCreateFeedParams{…})` | `POST /sdk-apps/{id}/feeds` | `broker.write` | — | ساخت فید |
| `c.Push.UpdateFeed(ctx, id, fid, &PushUpdateFeedParams{…})` | `PATCH /sdk-apps/{id}/feeds/{fid}` | `broker.write` | — | ویرایش فید |
| `c.Push.DeleteFeed(ctx, id, fid)` | `DELETE /sdk-apps/{id}/feeds/{fid}` | `broker.write` | — | حذف فید |
| `c.Push.CheckFeed(ctx, id, fid)` | `POST /sdk-apps/{id}/feeds/{fid}/check` | `broker.write` | — | بررسی فوری فید |

## voipRouting

| Call | HTTP | Scope | Sandbox | What it does |
|---|---|---|---|---|
| `c.VoipRouting.ListRoutes(ctx)` | `GET /voip/routes` | `sms.read` | — | مسیر تماس شماره‌ها |
| `c.VoipRouting.PutRoute(ctx, numberId, &VoipRoutingPutRouteParams{…})` | `PUT /voip/routes/{numberId}` | `sms.send` | — | تنظیم مسیر یک شماره |
| `c.VoipRouting.DeleteRoute(ctx, numberId)` | `DELETE /voip/routes/{numberId}` | `sms.send` | — | حذف مسیر شماره |
| `c.VoipRouting.RoutePreview(ctx, numberId, &VoipRoutingRoutePreviewParams{…})` | `GET /voip/routes/{numberId}/preview` | `sms.read` | — | پیش‌نمایش مسیر در یک زمان |
| `c.VoipRouting.ListGroups(ctx)` | `GET /voip/groups` | `sms.read` | — | گروه‌های زنگ |
| `c.VoipRouting.CreateGroup(ctx, &VoipRoutingCreateGroupParams{…})` | `POST /voip/groups` | `sms.send` | — | ساخت گروه زنگ |
| `c.VoipRouting.UpdateGroup(ctx, id, &VoipRoutingUpdateGroupParams{…})` | `PUT /voip/groups/{id}` | `sms.send` | — | ویرایش گروه زنگ |
| `c.VoipRouting.DeleteGroup(ctx, id)` | `DELETE /voip/groups/{id}` | `sms.send` | — | حذف گروه زنگ |
| `c.VoipRouting.ListIvrs(ctx)` | `GET /voip/ivrs` | `sms.read` | — | منوهای صوتی (IVR) |
| `c.VoipRouting.CreateIvr(ctx, &VoipRoutingCreateIvrParams{…})` | `POST /voip/ivrs` | `sms.send` | — | ساخت IVR |
| `c.VoipRouting.UpdateIvr(ctx, id, &VoipRoutingUpdateIvrParams{…})` | `PUT /voip/ivrs/{id}` | `sms.send` | — | ویرایش IVR |
| `c.VoipRouting.DeleteIvr(ctx, id)` | `DELETE /voip/ivrs/{id}` | `sms.send` | — | حذف IVR |
| `c.VoipRouting.ListTimeConditions(ctx)` | `GET /voip/time-conditions` | `sms.read` | — | شرط‌های زمانی |
| `c.VoipRouting.CreateTimeCondition(ctx, &VoipRoutingCreateTimeConditionParams{…})` | `POST /voip/time-conditions` | `sms.send` | — | ساخت شرط زمانی |
| `c.VoipRouting.UpdateTimeCondition(ctx, id, &VoipRoutingUpdateTimeConditionParams{…})` | `PUT /voip/time-conditions/{id}` | `sms.send` | — | ویرایش شرط زمانی |
| `c.VoipRouting.DeleteTimeCondition(ctx, id)` | `DELETE /voip/time-conditions/{id}` | `sms.send` | — | حذف شرط زمانی |
| `c.VoipRouting.ListExtensions(ctx)` | `GET /voip/extensions` | `sms.read` | — | شماره‌های داخلی |
| `c.VoipRouting.CreateExtension(ctx, &VoipRoutingCreateExtensionParams{…})` | `POST /voip/extensions` | `sms.send` | — | ساخت داخلی |
| `c.VoipRouting.UpdateExtension(ctx, id, &VoipRoutingUpdateExtensionParams{…})` | `PUT /voip/extensions/{id}` | `sms.send` | — | ویرایش داخلی |
| `c.VoipRouting.DeleteExtension(ctx, id)` | `DELETE /voip/extensions/{id}` | `sms.send` | — | حذف داخلی |

## voipSip

| Call | HTTP | Scope | Sandbox | What it does |
|---|---|---|---|---|
| `c.VoipSIP.List(ctx)` | `GET /voip/sip-accounts` | `sms.read` | — | حساب‌های SIP |
| `c.VoipSIP.Create(ctx, &VoipSIPCreateParams{…})` | `POST /voip/sip-accounts` | `sms.send` | — | ساخت حساب SIP |
| `c.VoipSIP.Update(ctx, id, &VoipSIPUpdateParams{…})` | `PATCH /voip/sip-accounts/{id}` | `sms.send` | — | تغییر داخلیِ حساب |
| `c.VoipSIP.Config(ctx, id)` | `GET /voip/sip-accounts/{id}/config` | `sms.read` | — | تنظیمات اتصال سافت‌فون |
| `c.VoipSIP.Credentials(ctx, id)` | `POST /voip/sip-accounts/{id}/credentials` | `sms.send` | — | دریافت اطلاعات ورود |
| `c.VoipSIP.Sync(ctx, id)` | `POST /voip/sip-accounts/{id}/sync` | `sms.send` | — | همگام‌سازی با مرکز تلفن |
| `c.VoipSIP.Rotate(ctx, id)` | `POST /voip/sip-accounts/{id}/rotate` | `sms.send` | — | چرخش رمز |
| `c.VoipSIP.Delete(ctx, id)` | `DELETE /voip/sip-accounts/{id}` | `sms.send` | — | حذف حساب SIP |
| `c.VoipSIP.Settings(ctx, id, &VoipSIPSettingsParams{…})` | `PUT /voip/sip-accounts/{id}/settings` | `sms.send` | — | تنظیم حساب SIP |

## voipLive

| Call | HTTP | Scope | Sandbox | What it does |
|---|---|---|---|---|
| `c.VoipLive.Hangup(ctx, id)` | `POST /voip/calls/{id}/hangup` | `sms.send` | — | قطع تماس |
| `c.VoipLive.Hold(ctx, id, &VoipLiveHoldParams{…})` | `POST /voip/calls/{id}/hold` | `sms.send` | — | نگه‌داشتن تماس |
| `c.VoipLive.Transfer(ctx, id, &VoipLiveTransferParams{…})` | `POST /voip/calls/{id}/transfer` | `sms.send` | — | انتقال تماس |
| `c.VoipLive.Spy(ctx, id, &VoipLiveSpyParams{…})` | `POST /voip/calls/{id}/spy` | `sms.send` | — | شنود سرپرست |
| `c.VoipLive.ListConferences(ctx)` | `GET /voip/conferences` | `sms.read` | — | کنفرانس‌ها |
| `c.VoipLive.CreateConference(ctx, &VoipLiveCreateConferenceParams{…})` | `POST /voip/conferences` | `sms.send` | — | ساخت کنفرانس |
| `c.VoipLive.AddParticipant(ctx, id, &VoipLiveAddParticipantParams{…})` | `POST /voip/conferences/{id}/participants` | `sms.send` | — | افزودن شرکت‌کننده |
| `c.VoipLive.EndConference(ctx, id)` | `POST /voip/conferences/{id}/end` | `sms.send` | — | پایان کنفرانس |

## voipCampaign

| Call | HTTP | Scope | Sandbox | What it does |
|---|---|---|---|---|
| `c.VoipCampaign.List(ctx)` | `GET /voip/campaigns` | `sms.read` | — | کمپین‌های تماس |
| `c.VoipCampaign.Create(ctx, &VoipCampaignCreateParams{…})` | `POST /voip/campaigns` | `sms.send` | — | ساخت کمپین تماس |
| `c.VoipCampaign.Get(ctx, id)` | `GET /voip/campaigns/{id}` | `sms.read` | — | جزئیات کمپین |
| `c.VoipCampaign.Targets(ctx, id, &VoipCampaignTargetsParams{…})` | `GET /voip/campaigns/{id}/targets` | `sms.read` | — | مخاطبان کمپین |
| `c.VoipCampaign.Results(ctx, id)` | `GET /voip/campaigns/{id}/results` | `sms.read` | — | نتایج کمپین |
| `c.VoipCampaign.Start(ctx, id)` | `POST /voip/campaigns/{id}/start` | `sms.send` | — | شروع کمپین |
| `c.VoipCampaign.Pause(ctx, id)` | `POST /voip/campaigns/{id}/pause` | `sms.send` | — | توقف کمپین |
| `c.VoipCampaign.Cancel(ctx, id)` | `POST /voip/campaigns/{id}/cancel` | `sms.send` | — | لغو کمپین |
| `c.VoipCampaign.CreateVoiceConfirm(ctx, &VoipCampaignCreateVoiceConfirmParams{…})` | `POST /voice-confirm` | `sms.send` | — | تأیید تلفنی |
| `c.VoipCampaign.ListVoiceConfirm(ctx)` | `GET /voice-confirm` | `sms.read` | — | فهرست تأییدهای تلفنی |
| `c.VoipCampaign.GetVoiceConfirm(ctx, id)` | `GET /voice-confirm/{id}` | `sms.read` | — | نتیجهٔ تأیید تلفنی |
| `c.VoipCampaign.OtpVoices(ctx)` | `GET /voip/otp-voices` | `sms.read` | — | صداهای کد تأیید صوتی |

## voipRecords

| Call | HTTP | Scope | Sandbox | What it does |
|---|---|---|---|---|
| `c.VoipRecords.List(ctx, &VoipRecordsListParams{…})` | `GET /voip/recordings` | `sms.read` | — | ضبط‌ها و پیام‌های صوتی |
| `c.VoipRecords.Get(ctx, id)` | `GET /voip/recordings/{id}` | `sms.read` | — | جزئیات ضبط |
| `c.VoipRecords.Link(ctx, id)` | `POST /voip/recordings/{id}/link` | `sms.read` | — | لینک موقت شنیدن |
| `c.VoipRecords.Transcribe(ctx, id)` | `POST /voip/recordings/{id}/transcribe` | `sms.send` | — | رونویسی ضبط |
| `c.VoipRecords.Delete(ctx, id)` | `DELETE /voip/recordings/{id}` | `sms.send` | — | حذف ضبط |

## voipReports

| Call | HTTP | Scope | Sandbox | What it does |
|---|---|---|---|---|
| `c.VoipReports.Summary(ctx, &VoipReportsSummaryParams{…})` | `GET /voip/reports/summary` | `sms.read` | — | خلاصهٔ تماس‌ها |
| `c.VoipReports.Calls(ctx, &VoipReportsCallsParams{…})` | `GET /voip/reports/calls` | `sms.read` | — | گزارش تماس‌ها |
| `c.VoipReports.CSV(ctx, &VoipReportsCSVParams{…})` | `GET /voip/reports/calls.csv` | `sms.read` | — | خروجی CSV تماس‌ها |
| `c.VoipReports.ListBlock(ctx)` | `GET /voip/blocklist` | `sms.read` | — | فهرست مسدودی |
| `c.VoipReports.AddBlock(ctx, &VoipReportsAddBlockParams{…})` | `POST /voip/blocklist` | `sms.send` | — | مسدود کردن شماره |
| `c.VoipReports.RemoveBlock(ctx, id)` | `DELETE /voip/blocklist/{id}` | `sms.send` | — | رفع مسدودی |
| `c.VoipReports.PricingMine(ctx)` | `GET /voip/pricing` | `sms.read` | — | تعرفهٔ VoIP حساب من |

## voipFlow

| Call | HTTP | Scope | Sandbox | What it does |
|---|---|---|---|---|
| `c.VoipFlow.List(ctx)` | `GET /voip/flows` | `sms.read` | — | بوم‌های مسیر تماس |
| `c.VoipFlow.Get(ctx, numberId)` | `GET /voip/flows/{numberId}` | `sms.read` | — | بوم یک شماره |
| `c.VoipFlow.Save(ctx, numberId, &VoipFlowSaveParams{…})` | `PUT /voip/flows/{numberId}` | `sms.send` | — | ذخیرهٔ پیش‌نویس بوم |
| `c.VoipFlow.Delete(ctx, numberId)` | `DELETE /voip/flows/{numberId}` | `sms.send` | — | حذف بوم |
| `c.VoipFlow.Publish(ctx, numberId, &VoipFlowPublishParams{…})` | `POST /voip/flows/{numberId}/publish` | `sms.send` | — | انتشار بوم |
| `c.VoipFlow.Unpublish(ctx, numberId)` | `POST /voip/flows/{numberId}/unpublish` | `sms.send` | — | لغو انتشار |
| `c.VoipFlow.Import(ctx, numberId)` | `POST /voip/flows/{numberId}/import` | `sms.send` | — | درون‌ریزی مسیر موجود به بوم |
| `c.VoipFlow.Simulate(ctx, numberId, &VoipFlowSimulateParams{…})` | `POST /voip/flows/{numberId}/simulate` | `sms.read` | — | شبیه‌سازی تماس روی بوم |
| `c.VoipFlow.Check(ctx, &VoipFlowCheckParams{…})` | `POST /voip/flows/check` | `sms.read` | — | اعتبارسنجی نمودار |
| `c.VoipFlow.Layout(ctx, &VoipFlowLayoutParams{…})` | `POST /voip/flows/layout` | `sms.read` | — | چیدمان خودکار نمودار |
| `c.VoipFlow.AI(ctx, &VoipFlowAIParams{…})` | `POST /voip/flows/ai/draft` | `sms.send` | — | پیش‌نویس هوشمند بوم |

## voipNotify

| Call | HTTP | Scope | Sandbox | What it does |
|---|---|---|---|---|
| `c.VoipNotify.ListSecrets(ctx)` | `GET /voip/notify/secrets` | `sms.read` | — | رمزهای امضای وب‌هوک |
| `c.VoipNotify.CreateSecret(ctx, &VoipNotifyCreateSecretParams{…})` | `POST /voip/notify/secrets` | `sms.send` | — | ساخت رمز امضا |
| `c.VoipNotify.DeleteSecret(ctx, id)` | `DELETE /voip/notify/secrets/{id}` | `sms.send` | — | حذف رمز امضا |
| `c.VoipNotify.NotifyJobs(ctx)` | `GET /voip/notify/jobs` | `sms.read` | — | اعلان‌های اخیر |
| `c.VoipNotify.ListDialActions(ctx)` | `GET /voip/dial-actions` | `sms.read` | — | کدهای شماره‌گیری |
| `c.VoipNotify.CreateDialAction(ctx, &VoipNotifyCreateDialActionParams{…})` | `POST /voip/dial-actions` | `sms.send` | — | ساخت کد شماره‌گیری |
| `c.VoipNotify.UpdateDialAction(ctx, id, &VoipNotifyUpdateDialActionParams{…})` | `PUT /voip/dial-actions/{id}` | `sms.send` | — | ویرایش کد شماره‌گیری |
| `c.VoipNotify.DeleteDialAction(ctx, id)` | `DELETE /voip/dial-actions/{id}` | `sms.send` | — | حذف کد شماره‌گیری |

## voipWorkspaces

| Call | HTTP | Scope | Sandbox | What it does |
|---|---|---|---|---|
| `c.VoipWorkspaces.List(ctx)` | `GET /voip/workspaces` | `sms.read` | — | فهرست پروژه‌های VoIP |
| `c.VoipWorkspaces.Create(ctx, &VoipWorkspacesCreateParams{…})` | `POST /voip/workspaces` | `sms.send` | — | ساخت پروژهٔ VoIP |
| `c.VoipWorkspaces.Get(ctx, id)` | `GET /voip/workspaces/{id}` | `sms.read` | — | جزئیات پروژهٔ VoIP |
| `c.VoipWorkspaces.Rename(ctx, id, &VoipWorkspacesRenameParams{…})` | `PATCH /voip/workspaces/{id}` | `sms.send` | — | تغییر نام پروژهٔ VoIP |
| `c.VoipWorkspaces.Delete(ctx, id)` | `DELETE /voip/workspaces/{id}` | `sms.send` | — | حذف پروژهٔ VoIP |
| `c.VoipWorkspaces.RotateAgent(ctx, id)` | `POST /voip/workspaces/{id}/agent/rotate` | `sms.send` | — | چرخش توکن عامل سانترال |
| `c.VoipWorkspaces.GetServer(ctx, id)` | `GET /voip/workspaces/{id}/server` | `sms.read` | — | خواندن تنظیم سرور |
| `c.VoipWorkspaces.PutServer(ctx, id, &VoipWorkspacesPutServerParams{…})` | `PUT /voip/workspaces/{id}/server` | `sms.send` | — | ذخیرهٔ تنظیم سرور |
| `c.VoipWorkspaces.AttachNumber(ctx, id, &VoipWorkspacesAttachNumberParams{…})` | `POST /voip/workspaces/{id}/numbers` | `sms.send` | — | اتصال شمارهٔ خریداری‌شده |
| `c.VoipWorkspaces.DetachNumber(ctx, id, numberId)` | `DELETE /voip/workspaces/{id}/numbers/{numberId}` | `sms.send` | — | جدا کردن شماره از پروژه |
| `c.VoipWorkspaces.RegisterOwnNumbers(ctx, id, &VoipWorkspacesRegisterOwnNumbersParams{…})` | `POST /voip/workspaces/{id}/own-numbers` | `sms.send` | — | ثبت شماره‌های خودتان |
| `c.VoipWorkspaces.CreateTrunk(ctx, id, &VoipWorkspacesCreateTrunkParams{…})` | `POST /voip/workspaces/{id}/trunks` | `sms.send` | — | ساخت ترانک سفارشی |
| `c.VoipWorkspaces.TrunkPlatform(ctx, id, &VoipWorkspacesTrunkPlatformParams{…})` | `POST /voip/workspaces/{id}/trunks/platform` | `sms.send` | — | ساخت ترانک روی شمارهٔ ما |
| `c.VoipWorkspaces.UpdateTrunk(ctx, id, trunkId, &VoipWorkspacesUpdateTrunkParams{…})` | `PUT /voip/workspaces/{id}/trunks/{trunkId}` | `sms.send` | — | ویرایش ترانک |
| `c.VoipWorkspaces.LoginTrunk(ctx, id, trunkId)` | `POST /voip/workspaces/{id}/trunks/{trunkId}/login` | `sms.send` | — | ورود ترانک |
| `c.VoipWorkspaces.SyncTrunk(ctx, id, trunkId)` | `POST /voip/workspaces/{id}/trunks/{trunkId}/sync` | `sms.send` | — | همگام‌سازی ترانک |
| `c.VoipWorkspaces.CheckTrunk(ctx, id)` | `POST /voip/workspaces/{id}/trunks/check` | `sms.read` | — | بررسی وضعیت ترانک‌ها |
| `c.VoipWorkspaces.DeleteTrunk(ctx, id, trunkId)` | `DELETE /voip/workspaces/{id}/trunks/{trunkId}` | `sms.send` | — | حذف ترانک |
