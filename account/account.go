package account

import (
	"encoding/json"
	"errors"
	"strings"

	"github.com/appwrite/sdk-for-go/v7/client"
	"github.com/appwrite/sdk-for-go/v7/models"
)

// Account service
type Account struct {
	client client.Client
}

func New(clt client.Client) *Account {
	return &Account{
		client: clt,
	}
}

// Get get the currently logged in user.
func (srv *Account) Get() (*models.User, error) {
	path := "/account"
	params := map[string]interface{}{}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("GET", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.User{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.User
	parsed, ok := resp.Result.(models.User)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

type CreateOptions struct {
	Name           string
	enabledSetters map[string]bool
}

func (options CreateOptions) New() *CreateOptions {
	options.enabledSetters = map[string]bool{"Name": false}
	return &options
}

type CreateOption func(*CreateOptions)

func (srv *Account) WithCreateName(v string) CreateOption {
	return func(o *CreateOptions) {
		o.Name = v
		o.enabledSetters["Name"] = true
	}
}

// Create use this endpoint to allow a new user to register a new account in
// your project. After the user registration completes successfully, you can
// use the
// [/account/verfication](https://appwrite.io/docs/references/cloud/client-web/account#createVerification)
// route to start verifying the user email address. To allow the new user to
// login to their new account, you need to create a new [account
// session](https://appwrite.io/docs/references/cloud/client-web/account#createEmailSession).
func (srv *Account) Create(UserId string, Email string, Password string, optionalSetters ...CreateOption) (*models.User, error) {
	path := "/account"
	options := CreateOptions{}.New()
	for _, opt := range optionalSetters {
		opt(options)
	}
	params := map[string]interface{}{}
	params["userId"] = UserId
	params["email"] = Email
	params["password"] = Password
	if options.enabledSetters["Name"] {
		params["name"] = options.Name
	}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("POST", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.User{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.User
	parsed, ok := resp.Result.(models.User)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

type ListConsentsOptions struct {
	Queries        []string
	Total          bool
	enabledSetters map[string]bool
}

func (options ListConsentsOptions) New() *ListConsentsOptions {
	options.enabledSetters = map[string]bool{"Queries": false, "Total": false}
	return &options
}

type ListConsentsOption func(*ListConsentsOptions)

func (srv *Account) WithListConsentsQueries(v []string) ListConsentsOption {
	return func(o *ListConsentsOptions) {
		o.Queries = v
		o.enabledSetters["Queries"] = true
	}
}
func (srv *Account) WithListConsentsTotal(v bool) ListConsentsOption {
	return func(o *ListConsentsOptions) {
		o.Total = v
		o.enabledSetters["Total"] = true
	}
}

// ListConsents get a list of the OAuth2 consents the current user has given
// to third-party apps.
func (srv *Account) ListConsents(optionalSetters ...ListConsentsOption) (*models.Oauth2ConsentList, error) {
	path := "/account/consents"
	options := ListConsentsOptions{}.New()
	for _, opt := range optionalSetters {
		opt(options)
	}
	params := map[string]interface{}{}
	if options.enabledSetters["Queries"] {
		params["queries"] = options.Queries
	}
	if options.enabledSetters["Total"] {
		params["total"] = options.Total
	}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("GET", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.Oauth2ConsentList{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.Oauth2ConsentList
	parsed, ok := resp.Result.(models.Oauth2ConsentList)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// GetConsent get an OAuth2 consent the current user has given to a
// third-party app by its unique ID.
func (srv *Account) GetConsent(ConsentId string) (*models.Oauth2Consent, error) {
	if ConsentId == "" {
		return nil, errors.New("Missing required parameter: \"consentId\"")
	}

	r := strings.NewReplacer("{consentId}", client.EncodePath(ConsentId))
	path := r.Replace("/account/consents/{consentId}")
	params := map[string]interface{}{}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("GET", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.Oauth2Consent{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.Oauth2Consent
	parsed, ok := resp.Result.(models.Oauth2Consent)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// DeleteConsent delete an OAuth2 consent by its unique ID. All token families
// issued under the consent are revoked, and the app must ask for consent
// again to regain access.
func (srv *Account) DeleteConsent(ConsentId string) (*interface{}, error) {
	if ConsentId == "" {
		return nil, errors.New("Missing required parameter: \"consentId\"")
	}

	r := strings.NewReplacer("{consentId}", client.EncodePath(ConsentId))
	path := r.Replace("/account/consents/{consentId}")
	params := map[string]interface{}{}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("DELETE", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		var parsed interface{}

		err = json.Unmarshal(bytes, &parsed)
		if err != nil {
			return nil, err
		}
		return &parsed, nil
	}
	var parsed interface{}
	parsed, ok := resp.Result.(interface{})
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

type ListConsentTokensOptions struct {
	Queries        []string
	Total          bool
	enabledSetters map[string]bool
}

func (options ListConsentTokensOptions) New() *ListConsentTokensOptions {
	options.enabledSetters = map[string]bool{"Queries": false, "Total": false}
	return &options
}

type ListConsentTokensOption func(*ListConsentTokensOptions)

func (srv *Account) WithListConsentTokensQueries(v []string) ListConsentTokensOption {
	return func(o *ListConsentTokensOptions) {
		o.Queries = v
		o.enabledSetters["Queries"] = true
	}
}
func (srv *Account) WithListConsentTokensTotal(v bool) ListConsentTokensOption {
	return func(o *ListConsentTokensOptions) {
		o.Total = v
		o.enabledSetters["Total"] = true
	}
}

// ListConsentTokens get a list of the token families issued under an OAuth2
// consent. Each entry represents one authorized device or session; the token
// secrets themselves are never returned.
func (srv *Account) ListConsentTokens(ConsentId string, optionalSetters ...ListConsentTokensOption) (*models.Oauth2ConsentTokenList, error) {
	if ConsentId == "" {
		return nil, errors.New("Missing required parameter: \"consentId\"")
	}

	r := strings.NewReplacer("{consentId}", client.EncodePath(ConsentId))
	path := r.Replace("/account/consents/{consentId}/tokens")
	options := ListConsentTokensOptions{}.New()
	for _, opt := range optionalSetters {
		opt(options)
	}
	params := map[string]interface{}{}
	if options.enabledSetters["Queries"] {
		params["queries"] = options.Queries
	}
	if options.enabledSetters["Total"] {
		params["total"] = options.Total
	}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("GET", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.Oauth2ConsentTokenList{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.Oauth2ConsentTokenList
	parsed, ok := resp.Result.(models.Oauth2ConsentTokenList)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// GetConsentToken get a token family issued under an OAuth2 consent by its
// unique ID. The token secrets themselves are never returned.
func (srv *Account) GetConsentToken(ConsentId string, TokenId string) (*models.Oauth2ConsentToken, error) {
	if ConsentId == "" {
		return nil, errors.New("Missing required parameter: \"consentId\"")
	}
	if TokenId == "" {
		return nil, errors.New("Missing required parameter: \"tokenId\"")
	}

	r := strings.NewReplacer("{consentId}", client.EncodePath(ConsentId), "{tokenId}", client.EncodePath(TokenId))
	path := r.Replace("/account/consents/{consentId}/tokens/{tokenId}")
	params := map[string]interface{}{}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("GET", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.Oauth2ConsentToken{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.Oauth2ConsentToken
	parsed, ok := resp.Result.(models.Oauth2ConsentToken)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// DeleteConsentToken delete a token family issued under an OAuth2 consent by
// its unique ID. The access and refresh tokens of the family stop working
// immediately; other token families and the consent itself are unaffected.
func (srv *Account) DeleteConsentToken(ConsentId string, TokenId string) (*interface{}, error) {
	if ConsentId == "" {
		return nil, errors.New("Missing required parameter: \"consentId\"")
	}
	if TokenId == "" {
		return nil, errors.New("Missing required parameter: \"tokenId\"")
	}

	r := strings.NewReplacer("{consentId}", client.EncodePath(ConsentId), "{tokenId}", client.EncodePath(TokenId))
	path := r.Replace("/account/consents/{consentId}/tokens/{tokenId}")
	params := map[string]interface{}{}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("DELETE", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		var parsed interface{}

		err = json.Unmarshal(bytes, &parsed)
		if err != nil {
			return nil, err
		}
		return &parsed, nil
	}
	var parsed interface{}
	parsed, ok := resp.Result.(interface{})
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// CreateDevice create an account switching device. A device is a container,
// scoped to one browser or app install, that holds multiple sessions and
// tracks which one is active. Once a device exists, session creation
// endpoints attach the new session to it automatically, so a single browser
// can stay signed in to several accounts and switch between them. A device
// holds at most one session per user: signing in again as a user it already
// holds replaces that user's session. The device lives as long as its newest
// session.
//
// The device secret is returned in a cookie. Run this on app start: if the
// browser already has a valid device, the existing one is returned with the
// same status code instead of an error, so it is always safe to call.
//
// Every session that joins the device rotates the device secret and re-issues
// the cookie, so an earlier copy of the secret stops working. A client that
// keeps the secret itself, rather than relying on the cookie, must replace it
// from each session response.
func (srv *Account) CreateDevice() (*models.Device, error) {
	path := "/account/devices"
	params := map[string]interface{}{}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("POST", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.Device{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.Device
	parsed, ok := resp.Result.(models.Device)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// GetDevice get the account switching device for the current browser,
// including every session it holds, the name of the user each session belongs
// to, and the ID of the active session. Use the string 'current' to reference
// the current browser's device.
func (srv *Account) GetDevice(DeviceId string) (*models.Device, error) {
	if DeviceId == "" {
		return nil, errors.New("Missing required parameter: \"deviceId\"")
	}

	r := strings.NewReplacer("{deviceId}", client.EncodePath(DeviceId))
	path := r.Replace("/account/devices/{deviceId}")
	params := map[string]interface{}{}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("GET", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.Device{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.Device
	parsed, ok := resp.Result.(models.Device)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// DeleteDevice delete the account switching device for the current browser.
// Every session the device holds is signed out, each firing its own session
// delete event, the device is removed, and both the device and session
// cookies are cleared. Use the string 'current' to reference the current
// browser's device.
func (srv *Account) DeleteDevice(DeviceId string) (*interface{}, error) {
	if DeviceId == "" {
		return nil, errors.New("Missing required parameter: \"deviceId\"")
	}

	r := strings.NewReplacer("{deviceId}", client.EncodePath(DeviceId))
	path := r.Replace("/account/devices/{deviceId}")
	params := map[string]interface{}{}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("DELETE", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		var parsed interface{}

		err = json.Unmarshal(bytes, &parsed)
		if err != nil {
			return nil, err
		}
		return &parsed, nil
	}
	var parsed interface{}
	parsed, ok := resp.Result.(interface{})
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// UpdateDeviceSession switch the active account on an account switching
// device to one of the sessions it holds. The chosen session becomes active
// and its secret is written to the browser's session cookie, so subsequent
// requests authenticate as that account. Use the string 'current' to
// reference the current browser's device.
//
// Switching rotates the chosen session's secret. Any other holder of that
// session, such as a copy kept elsewhere, stops working, so a session should
// not be shared across devices.
func (srv *Account) UpdateDeviceSession(DeviceId string, SessionId string) (*models.Session, error) {
	if DeviceId == "" {
		return nil, errors.New("Missing required parameter: \"deviceId\"")
	}

	r := strings.NewReplacer("{deviceId}", client.EncodePath(DeviceId))
	path := r.Replace("/account/devices/{deviceId}/session")
	params := map[string]interface{}{}
	params["sessionId"] = SessionId
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("PATCH", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.Session{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.Session
	parsed, ok := resp.Result.(models.Session)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// UpdateEmail update currently logged in user account email address. After
// changing user address, the user confirmation status will get reset. A new
// confirmation email is not sent automatically however you can use the send
// confirmation email endpoint again to send the confirmation email. For
// security measures, user password is required to complete this request.
// This endpoint can also be used to convert an anonymous account to a normal
// one, by passing an email address and a new password.
func (srv *Account) UpdateEmail(Email string, Password string) (*models.User, error) {
	path := "/account/email"
	params := map[string]interface{}{}
	params["email"] = Email
	params["password"] = Password
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("PATCH", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.User{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.User
	parsed, ok := resp.Result.(models.User)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

type ListIdentitiesOptions struct {
	Queries        []string
	Total          bool
	enabledSetters map[string]bool
}

func (options ListIdentitiesOptions) New() *ListIdentitiesOptions {
	options.enabledSetters = map[string]bool{"Queries": false, "Total": false}
	return &options
}

type ListIdentitiesOption func(*ListIdentitiesOptions)

func (srv *Account) WithListIdentitiesQueries(v []string) ListIdentitiesOption {
	return func(o *ListIdentitiesOptions) {
		o.Queries = v
		o.enabledSetters["Queries"] = true
	}
}
func (srv *Account) WithListIdentitiesTotal(v bool) ListIdentitiesOption {
	return func(o *ListIdentitiesOptions) {
		o.Total = v
		o.enabledSetters["Total"] = true
	}
}

// ListIdentities get the list of identities for the currently logged in user.
func (srv *Account) ListIdentities(optionalSetters ...ListIdentitiesOption) (*models.IdentityList, error) {
	path := "/account/identities"
	options := ListIdentitiesOptions{}.New()
	for _, opt := range optionalSetters {
		opt(options)
	}
	params := map[string]interface{}{}
	if options.enabledSetters["Queries"] {
		params["queries"] = options.Queries
	}
	if options.enabledSetters["Total"] {
		params["total"] = options.Total
	}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("GET", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.IdentityList{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.IdentityList
	parsed, ok := resp.Result.(models.IdentityList)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// DeleteIdentity delete an identity by its unique ID.
func (srv *Account) DeleteIdentity(IdentityId string) (*interface{}, error) {
	if IdentityId == "" {
		return nil, errors.New("Missing required parameter: \"identityId\"")
	}

	r := strings.NewReplacer("{identityId}", client.EncodePath(IdentityId))
	path := r.Replace("/account/identities/{identityId}")
	params := map[string]interface{}{}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("DELETE", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		var parsed interface{}

		err = json.Unmarshal(bytes, &parsed)
		if err != nil {
			return nil, err
		}
		return &parsed, nil
	}
	var parsed interface{}
	parsed, ok := resp.Result.(interface{})
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

type ListMembershipsOptions struct {
	Queries        []string
	Total          bool
	enabledSetters map[string]bool
}

func (options ListMembershipsOptions) New() *ListMembershipsOptions {
	options.enabledSetters = map[string]bool{"Queries": false, "Total": false}
	return &options
}

type ListMembershipsOption func(*ListMembershipsOptions)

func (srv *Account) WithListMembershipsQueries(v []string) ListMembershipsOption {
	return func(o *ListMembershipsOptions) {
		o.Queries = v
		o.enabledSetters["Queries"] = true
	}
}
func (srv *Account) WithListMembershipsTotal(v bool) ListMembershipsOption {
	return func(o *ListMembershipsOptions) {
		o.Total = v
		o.enabledSetters["Total"] = true
	}
}

// ListMemberships get the team memberships of the currently logged in user.
func (srv *Account) ListMemberships(optionalSetters ...ListMembershipsOption) (*models.MembershipList, error) {
	path := "/account/memberships"
	options := ListMembershipsOptions{}.New()
	for _, opt := range optionalSetters {
		opt(options)
	}
	params := map[string]interface{}{}
	if options.enabledSetters["Queries"] {
		params["queries"] = options.Queries
	}
	if options.enabledSetters["Total"] {
		params["total"] = options.Total
	}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("GET", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.MembershipList{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.MembershipList
	parsed, ok := resp.Result.(models.MembershipList)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// UpdateMFA enable or disable MFA on an account.
func (srv *Account) UpdateMFA(Mfa bool) (*models.User, error) {
	path := "/account/mfa"
	params := map[string]interface{}{}
	params["mfa"] = Mfa
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("PATCH", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.User{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.User
	parsed, ok := resp.Result.(models.User)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// CreateMfaAuthenticator add an authenticator app to be used as an MFA
// factor. Verify the authenticator using the [verify
// authenticator](/docs/references/cloud/client-web/account#updateMfaAuthenticator)
// method.
//
// Deprecated: This API has been deprecated since 1.8.0. Please use `Account.createMFAAuthenticator` instead.
func (srv *Account) CreateMfaAuthenticator(Type string) (*models.MfaType, error) {
	r := strings.NewReplacer("{type}", client.EncodePath(Type))
	path := r.Replace("/account/mfa/authenticators/{type}")
	params := map[string]interface{}{}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("POST", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.MfaType{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.MfaType
	parsed, ok := resp.Result.(models.MfaType)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// CreateMFAAuthenticator add an authenticator app to be used as an MFA
// factor. Verify the authenticator using the [verify
// authenticator](/docs/references/cloud/client-web/account#updateMfaAuthenticator)
// method.
func (srv *Account) CreateMFAAuthenticator(Type string) (*models.MfaType, error) {
	r := strings.NewReplacer("{type}", client.EncodePath(Type))
	path := r.Replace("/account/mfa/authenticators/{type}")
	params := map[string]interface{}{}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("POST", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.MfaType{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.MfaType
	parsed, ok := resp.Result.(models.MfaType)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// UpdateMfaAuthenticator verify an authenticator app after adding it using
// the [add
// authenticator](/docs/references/cloud/client-web/account#createMfaAuthenticator)
// method.
//
// Deprecated: This API has been deprecated since 1.8.0. Please use `Account.updateMFAAuthenticator` instead.
func (srv *Account) UpdateMfaAuthenticator(Type string, Otp string) (*models.User, error) {
	r := strings.NewReplacer("{type}", client.EncodePath(Type))
	path := r.Replace("/account/mfa/authenticators/{type}")
	params := map[string]interface{}{}
	params["otp"] = Otp
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("PUT", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.User{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.User
	parsed, ok := resp.Result.(models.User)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// UpdateMFAAuthenticator verify an authenticator app after adding it using
// the [add
// authenticator](/docs/references/cloud/client-web/account#createMfaAuthenticator)
// method.
func (srv *Account) UpdateMFAAuthenticator(Type string, Otp string) (*models.User, error) {
	r := strings.NewReplacer("{type}", client.EncodePath(Type))
	path := r.Replace("/account/mfa/authenticators/{type}")
	params := map[string]interface{}{}
	params["otp"] = Otp
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("PUT", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.User{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.User
	parsed, ok := resp.Result.(models.User)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// DeleteMfaAuthenticator delete an authenticator for a user by ID.
//
// Deprecated: This API has been deprecated since 1.8.0. Please use `Account.deleteMFAAuthenticator` instead.
func (srv *Account) DeleteMfaAuthenticator(Type string) (*interface{}, error) {
	r := strings.NewReplacer("{type}", client.EncodePath(Type))
	path := r.Replace("/account/mfa/authenticators/{type}")
	params := map[string]interface{}{}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("DELETE", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		var parsed interface{}

		err = json.Unmarshal(bytes, &parsed)
		if err != nil {
			return nil, err
		}
		return &parsed, nil
	}
	var parsed interface{}
	parsed, ok := resp.Result.(interface{})
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// DeleteMFAAuthenticator delete an authenticator for a user by ID.
func (srv *Account) DeleteMFAAuthenticator(Type string) (*interface{}, error) {
	r := strings.NewReplacer("{type}", client.EncodePath(Type))
	path := r.Replace("/account/mfa/authenticators/{type}")
	params := map[string]interface{}{}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("DELETE", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		var parsed interface{}

		err = json.Unmarshal(bytes, &parsed)
		if err != nil {
			return nil, err
		}
		return &parsed, nil
	}
	var parsed interface{}
	parsed, ok := resp.Result.(interface{})
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// CreateMfaChallenge begin the process of MFA verification after sign-in.
// Finish the flow with
// [updateMfaChallenge](/docs/references/cloud/client-web/account#updateMfaChallenge)
// method.
//
// Deprecated: This API has been deprecated since 1.8.0. Please use `Account.createMFAChallenge` instead.
func (srv *Account) CreateMfaChallenge(Factor string) (*models.MfaChallenge, error) {
	path := "/account/mfa/challenges"
	params := map[string]interface{}{}
	params["factor"] = Factor
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("POST", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.MfaChallenge{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.MfaChallenge
	parsed, ok := resp.Result.(models.MfaChallenge)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// CreateMFAChallenge begin the process of MFA verification after sign-in.
// Finish the flow with
// [updateMfaChallenge](/docs/references/cloud/client-web/account#updateMfaChallenge)
// method.
func (srv *Account) CreateMFAChallenge(Factor string) (*models.MfaChallenge, error) {
	path := "/account/mfa/challenges"
	params := map[string]interface{}{}
	params["factor"] = Factor
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("POST", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.MfaChallenge{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.MfaChallenge
	parsed, ok := resp.Result.(models.MfaChallenge)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// UpdateMfaChallenge complete the MFA challenge by providing the one-time
// password. Finish the process of MFA verification by providing the one-time
// password. To begin the flow, use
// [createMfaChallenge](/docs/references/cloud/client-web/account#createMfaChallenge)
// method.
//
// Deprecated: This API has been deprecated since 1.8.0. Please use `Account.updateMFAChallenge` instead.
func (srv *Account) UpdateMfaChallenge(ChallengeId string, Otp string) (*models.Session, error) {
	path := "/account/mfa/challenges"
	params := map[string]interface{}{}
	params["challengeId"] = ChallengeId
	params["otp"] = Otp
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("PUT", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.Session{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.Session
	parsed, ok := resp.Result.(models.Session)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// UpdateMFAChallenge complete the MFA challenge by providing the one-time
// password. Finish the process of MFA verification by providing the one-time
// password. To begin the flow, use
// [createMfaChallenge](/docs/references/cloud/client-web/account#createMfaChallenge)
// method.
func (srv *Account) UpdateMFAChallenge(ChallengeId string, Otp string) (*models.Session, error) {
	path := "/account/mfa/challenges"
	params := map[string]interface{}{}
	params["challengeId"] = ChallengeId
	params["otp"] = Otp
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("PUT", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.Session{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.Session
	parsed, ok := resp.Result.(models.Session)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// ListMfaFactors list the factors available on the account to be used as a
// MFA challange.
//
// Deprecated: This API has been deprecated since 1.8.0. Please use `Account.listMFAFactors` instead.
func (srv *Account) ListMfaFactors() (*models.MfaFactors, error) {
	path := "/account/mfa/factors"
	params := map[string]interface{}{}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("GET", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.MfaFactors{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.MfaFactors
	parsed, ok := resp.Result.(models.MfaFactors)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// ListMFAFactors list the factors available on the account to be used as a
// MFA challange.
func (srv *Account) ListMFAFactors() (*models.MfaFactors, error) {
	path := "/account/mfa/factors"
	params := map[string]interface{}{}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("GET", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.MfaFactors{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.MfaFactors
	parsed, ok := resp.Result.(models.MfaFactors)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// GetMfaRecoveryCodes get recovery codes that can be used as backup for MFA
// flow. Before getting codes, they must be generated using
// [createMfaRecoveryCodes](/docs/references/cloud/client-web/account#createMfaRecoveryCodes)
// method. An OTP challenge is required to read recovery codes.
//
// Deprecated: This API has been deprecated since 1.8.0. Please use `Account.getMFARecoveryCodes` instead.
func (srv *Account) GetMfaRecoveryCodes() (*models.MfaRecoveryCodes, error) {
	path := "/account/mfa/recovery-codes"
	params := map[string]interface{}{}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("GET", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.MfaRecoveryCodes{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.MfaRecoveryCodes
	parsed, ok := resp.Result.(models.MfaRecoveryCodes)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// GetMFARecoveryCodes get recovery codes that can be used as backup for MFA
// flow. Before getting codes, they must be generated using
// [createMfaRecoveryCodes](/docs/references/cloud/client-web/account#createMfaRecoveryCodes)
// method. An OTP challenge is required to read recovery codes.
func (srv *Account) GetMFARecoveryCodes() (*models.MfaRecoveryCodes, error) {
	path := "/account/mfa/recovery-codes"
	params := map[string]interface{}{}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("GET", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.MfaRecoveryCodes{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.MfaRecoveryCodes
	parsed, ok := resp.Result.(models.MfaRecoveryCodes)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// CreateMfaRecoveryCodes generate recovery codes as backup for MFA flow. It's
// recommended to generate and show them immediately after the user
// successfully adds their authenticator. Once MFA is enabled on the account,
// a recent MFA challenge is required to generate them. Recovery codes can be
// used as a MFA verification type in
// [createMfaChallenge](/docs/references/cloud/client-web/account#createMfaChallenge)
// method.
//
// Deprecated: This API has been deprecated since 1.8.0. Please use `Account.createMFARecoveryCodes` instead.
func (srv *Account) CreateMfaRecoveryCodes() (*models.MfaRecoveryCodes, error) {
	path := "/account/mfa/recovery-codes"
	params := map[string]interface{}{}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("POST", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.MfaRecoveryCodes{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.MfaRecoveryCodes
	parsed, ok := resp.Result.(models.MfaRecoveryCodes)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// CreateMFARecoveryCodes generate recovery codes as backup for MFA flow. It's
// recommended to generate and show them immediately after the user
// successfully adds their authenticator. Once MFA is enabled on the account,
// a recent MFA challenge is required to generate them. Recovery codes can be
// used as a MFA verification type in
// [createMfaChallenge](/docs/references/cloud/client-web/account#createMfaChallenge)
// method.
func (srv *Account) CreateMFARecoveryCodes() (*models.MfaRecoveryCodes, error) {
	path := "/account/mfa/recovery-codes"
	params := map[string]interface{}{}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("POST", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.MfaRecoveryCodes{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.MfaRecoveryCodes
	parsed, ok := resp.Result.(models.MfaRecoveryCodes)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// UpdateMfaRecoveryCodes regenerate recovery codes that can be used as backup
// for MFA flow. Before regenerating codes, they must be first generated using
// [createMfaRecoveryCodes](/docs/references/cloud/client-web/account#createMfaRecoveryCodes)
// method. An OTP challenge is required to regenreate recovery codes.
//
// Deprecated: This API has been deprecated since 1.8.0. Please use `Account.updateMFARecoveryCodes` instead.
func (srv *Account) UpdateMfaRecoveryCodes() (*models.MfaRecoveryCodes, error) {
	path := "/account/mfa/recovery-codes"
	params := map[string]interface{}{}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("PATCH", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.MfaRecoveryCodes{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.MfaRecoveryCodes
	parsed, ok := resp.Result.(models.MfaRecoveryCodes)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// UpdateMFARecoveryCodes regenerate recovery codes that can be used as backup
// for MFA flow. Before regenerating codes, they must be first generated using
// [createMfaRecoveryCodes](/docs/references/cloud/client-web/account#createMfaRecoveryCodes)
// method. An OTP challenge is required to regenreate recovery codes.
func (srv *Account) UpdateMFARecoveryCodes() (*models.MfaRecoveryCodes, error) {
	path := "/account/mfa/recovery-codes"
	params := map[string]interface{}{}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("PATCH", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.MfaRecoveryCodes{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.MfaRecoveryCodes
	parsed, ok := resp.Result.(models.MfaRecoveryCodes)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// UpdateName update currently logged in user account name.
func (srv *Account) UpdateName(Name string) (*models.User, error) {
	path := "/account/name"
	params := map[string]interface{}{}
	params["name"] = Name
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("PATCH", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.User{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.User
	parsed, ok := resp.Result.(models.User)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

type ListPasskeysOptions struct {
	Queries        []string
	Total          bool
	enabledSetters map[string]bool
}

func (options ListPasskeysOptions) New() *ListPasskeysOptions {
	options.enabledSetters = map[string]bool{"Queries": false, "Total": false}
	return &options
}

type ListPasskeysOption func(*ListPasskeysOptions)

func (srv *Account) WithListPasskeysQueries(v []string) ListPasskeysOption {
	return func(o *ListPasskeysOptions) {
		o.Queries = v
		o.enabledSetters["Queries"] = true
	}
}
func (srv *Account) WithListPasskeysTotal(v bool) ListPasskeysOption {
	return func(o *ListPasskeysOptions) {
		o.Total = v
		o.enabledSetters["Total"] = true
	}
}

// ListPasskeys get the list of verified passkeys registered by the currently
// logged in user.
func (srv *Account) ListPasskeys(optionalSetters ...ListPasskeysOption) (*models.PasskeyList, error) {
	path := "/account/passkeys"
	options := ListPasskeysOptions{}.New()
	for _, opt := range optionalSetters {
		opt(options)
	}
	params := map[string]interface{}{}
	if options.enabledSetters["Queries"] {
		params["queries"] = options.Queries
	}
	if options.enabledSetters["Total"] {
		params["total"] = options.Total
	}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("GET", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.PasskeyList{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.PasskeyList
	parsed, ok := resp.Result.(models.PasskeyList)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

type CreatePasskeyOptions struct {
	PasskeyId      string
	Name           string
	enabledSetters map[string]bool
}

func (options CreatePasskeyOptions) New() *CreatePasskeyOptions {
	options.enabledSetters = map[string]bool{"PasskeyId": false, "Name": false}
	return &options
}

type CreatePasskeyOption func(*CreatePasskeyOptions)

func (srv *Account) WithCreatePasskeyPasskeyId(v string) CreatePasskeyOption {
	return func(o *CreatePasskeyOptions) {
		o.PasskeyId = v
		o.enabledSetters["PasskeyId"] = true
	}
}
func (srv *Account) WithCreatePasskeyName(v string) CreatePasskeyOption {
	return func(o *CreatePasskeyOptions) {
		o.Name = v
		o.enabledSetters["Name"] = true
	}
}

// CreatePasskey start registering a passkey for the currently logged in user.
// The session must have signed in or completed an MFA challenge within the
// last 10 minutes. Pass the returned `publicKey` options to
// `navigator.credentials.create()`, then complete the registration with
// [Update passkey
// verification](/docs/references/cloud/client-web/account#updatePasskeyVerification).
// The passkey stays pending until verified, and the challenge expires after 5
// minutes.
func (srv *Account) CreatePasskey(optionalSetters ...CreatePasskeyOption) (*models.PasskeyChallenge, error) {
	path := "/account/passkeys"
	options := CreatePasskeyOptions{}.New()
	for _, opt := range optionalSetters {
		opt(options)
	}
	params := map[string]interface{}{}
	if options.enabledSetters["PasskeyId"] {
		params["passkeyId"] = options.PasskeyId
	}
	if options.enabledSetters["Name"] {
		params["name"] = options.Name
	}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("POST", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.PasskeyChallenge{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.PasskeyChallenge
	parsed, ok := resp.Result.(models.PasskeyChallenge)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// GetPasskey get a verified passkey of the currently logged in user by its
// unique ID.
func (srv *Account) GetPasskey(PasskeyId string) (*models.Passkey, error) {
	if PasskeyId == "" {
		return nil, errors.New("Missing required parameter: \"passkeyId\"")
	}

	r := strings.NewReplacer("{passkeyId}", client.EncodePath(PasskeyId))
	path := r.Replace("/account/passkeys/{passkeyId}")
	params := map[string]interface{}{}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("GET", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.Passkey{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.Passkey
	parsed, ok := resp.Result.(models.Passkey)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// UpdatePasskey rename a passkey of the currently logged in user.
func (srv *Account) UpdatePasskey(PasskeyId string, Name string) (*models.Passkey, error) {
	if PasskeyId == "" {
		return nil, errors.New("Missing required parameter: \"passkeyId\"")
	}

	r := strings.NewReplacer("{passkeyId}", client.EncodePath(PasskeyId))
	path := r.Replace("/account/passkeys/{passkeyId}")
	params := map[string]interface{}{}
	params["name"] = Name
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("PATCH", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.Passkey{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.Passkey
	parsed, ok := resp.Result.(models.Passkey)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// DeletePasskey delete a passkey from the currently logged in user. The
// passkey can no longer be used to sign in, although it may remain stored on
// the user's device. The session must have signed in or completed an MFA
// challenge within the last 10 minutes.
func (srv *Account) DeletePasskey(PasskeyId string) (*interface{}, error) {
	if PasskeyId == "" {
		return nil, errors.New("Missing required parameter: \"passkeyId\"")
	}

	r := strings.NewReplacer("{passkeyId}", client.EncodePath(PasskeyId))
	path := r.Replace("/account/passkeys/{passkeyId}")
	params := map[string]interface{}{}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("DELETE", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		var parsed interface{}

		err = json.Unmarshal(bytes, &parsed)
		if err != nil {
			return nil, err
		}
		return &parsed, nil
	}
	var parsed interface{}
	parsed, ok := resp.Result.(interface{})
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// UpdatePasskeyVerification complete a passkey registration started with
// [Create passkey](/docs/references/cloud/client-web/account#createPasskey).
// Pass the JSON form of the credential returned by
// `navigator.credentials.create()`, for example `credential.toJSON()`. Each
// registration can be verified once; a failed attempt requires starting it
// again.
func (srv *Account) UpdatePasskeyVerification(PasskeyId string, Credential interface{}) (*models.Passkey, error) {
	if PasskeyId == "" {
		return nil, errors.New("Missing required parameter: \"passkeyId\"")
	}

	r := strings.NewReplacer("{passkeyId}", client.EncodePath(PasskeyId))
	path := r.Replace("/account/passkeys/{passkeyId}/verification")
	params := map[string]interface{}{}
	params["credential"] = Credential
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("PUT", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.Passkey{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.Passkey
	parsed, ok := resp.Result.(models.Passkey)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

type UpdatePasswordOptions struct {
	OldPassword    string
	enabledSetters map[string]bool
}

func (options UpdatePasswordOptions) New() *UpdatePasswordOptions {
	options.enabledSetters = map[string]bool{"OldPassword": false}
	return &options
}

type UpdatePasswordOption func(*UpdatePasswordOptions)

func (srv *Account) WithUpdatePasswordOldPassword(v string) UpdatePasswordOption {
	return func(o *UpdatePasswordOptions) {
		o.OldPassword = v
		o.enabledSetters["OldPassword"] = true
	}
}

// UpdatePassword update currently logged in user password. For validation,
// user is required to pass in the new password, and the old password. For
// users created with OAuth, Team Invites and Magic URL, oldPassword is
// optional.
func (srv *Account) UpdatePassword(Password string, optionalSetters ...UpdatePasswordOption) (*models.User, error) {
	path := "/account/password"
	options := UpdatePasswordOptions{}.New()
	for _, opt := range optionalSetters {
		opt(options)
	}
	params := map[string]interface{}{}
	params["password"] = Password
	if options.enabledSetters["OldPassword"] {
		params["oldPassword"] = options.OldPassword
	}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("PATCH", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.User{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.User
	parsed, ok := resp.Result.(models.User)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// UpdatePhone update the currently logged in user's phone number. After
// updating the phone number, the phone verification status will be reset. A
// confirmation SMS is not sent automatically, however you can use the [POST
// /account/verification/phone](https://appwrite.io/docs/references/cloud/client-web/account#createPhoneVerification)
// endpoint to send a confirmation SMS.
func (srv *Account) UpdatePhone(Phone string, Password string) (*models.User, error) {
	path := "/account/phone"
	params := map[string]interface{}{}
	params["phone"] = Phone
	params["password"] = Password
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("PATCH", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.User{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.User
	parsed, ok := resp.Result.(models.User)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// GetPrefs get the preferences as a key-value object for the currently logged
// in user.
func (srv *Account) GetPrefs() (*models.Preferences, error) {
	path := "/account/prefs"
	params := map[string]interface{}{}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("GET", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.Preferences{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.Preferences
	parsed, ok := resp.Result.(models.Preferences)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// UpdatePrefs update currently logged in user account preferences. The object
// you pass is stored as is, and replaces any previous value. The maximum
// allowed prefs size is 64kB and throws error if exceeded.
func (srv *Account) UpdatePrefs(Prefs interface{}) (*models.User, error) {
	path := "/account/prefs"
	params := map[string]interface{}{}
	params["prefs"] = Prefs
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("PATCH", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.User{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.User
	parsed, ok := resp.Result.(models.User)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// CreateRecovery sends the user an email with a temporary secret key for
// password reset. When the user clicks the confirmation link he is redirected
// back to your app password reset URL with the secret key and email address
// values attached to the URL query string. Use the query string params to
// submit a request to the [PUT
// /account/recovery](https://appwrite.io/docs/references/cloud/client-web/account#updateRecovery)
// endpoint to complete the process. The verification link sent to the user's
// email address is valid for 1 hour.
func (srv *Account) CreateRecovery(Email string, Url string) (*models.Token, error) {
	path := "/account/recovery"
	params := map[string]interface{}{}
	params["email"] = Email
	params["url"] = Url
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("POST", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.Token{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.Token
	parsed, ok := resp.Result.(models.Token)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// UpdateRecovery use this endpoint to complete the user account password
// reset. Both the **userId** and **secret** arguments will be passed as query
// parameters to the redirect URL you have provided when sending your request
// to the [POST
// /account/recovery](https://appwrite.io/docs/references/cloud/client-web/account#createRecovery)
// endpoint.
//
// Please note that in order to avoid a [Redirect
// Attack](https://github.com/OWASP/CheatSheetSeries/blob/master/cheatsheets/Unvalidated_Redirects_and_Forwards_Cheat_Sheet.md)
// the only valid redirect URLs are the ones from domains you have set when
// adding your platforms in the console interface.
//
// The new password must satisfy the project's enabled password policies,
// including custom deny lists. Dictionary entries match the entire password
// case-sensitively; personal-data terms match substrings case-insensitively.
// Personal-data validation runs after token verification against the
// recovered user's ID, name, email, and phone, closing the previous recovery
// gap for profile-based checks. A rejected password leaves the existing
// credentials unchanged and the recovery token usable.
func (srv *Account) UpdateRecovery(UserId string, Secret string, Password string) (*models.Token, error) {
	path := "/account/recovery"
	params := map[string]interface{}{}
	params["userId"] = UserId
	params["secret"] = Secret
	params["password"] = Password
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("PUT", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.Token{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.Token
	parsed, ok := resp.Result.(models.Token)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

type CreateRecoveryOTPOptions struct {
	Phrase         bool
	enabledSetters map[string]bool
}

func (options CreateRecoveryOTPOptions) New() *CreateRecoveryOTPOptions {
	options.enabledSetters = map[string]bool{"Phrase": false}
	return &options
}

type CreateRecoveryOTPOption func(*CreateRecoveryOTPOptions)

func (srv *Account) WithCreateRecoveryOTPPhrase(v bool) CreateRecoveryOTPOption {
	return func(o *CreateRecoveryOTPOptions) {
		o.Phrase = v
		o.enabledSetters["Phrase"] = true
	}
}

// CreateRecoveryOTP use this endpoint to send a 6-digit password recovery
// code to the user's email address. Unlike
// [createRecovery](https://appwrite.io/docs/references/cloud/client-web/account#createRecovery),
// this method requires no redirect URL, which makes it suitable for mobile
// and desktop apps that cannot host a recovery page. Learn more about how to
// [complete the recovery
// process](https://appwrite.io/docs/references/cloud/client-web/account#updateRecoveryOTP).
// The code sent to the user's email address is valid for 15 minutes.
//
// Enable the **phrase** parameter to include a randomly generated security
// phrase in both the email and the response. Showing that phrase in your app
// lets the user confirm the email genuinely came from your request, which
// helps protect against phishing.
func (srv *Account) CreateRecoveryOTP(Email string, optionalSetters ...CreateRecoveryOTPOption) (*models.Token, error) {
	path := "/account/recovery/otp"
	options := CreateRecoveryOTPOptions{}.New()
	for _, opt := range optionalSetters {
		opt(options)
	}
	params := map[string]interface{}{}
	params["email"] = Email
	if options.enabledSetters["Phrase"] {
		params["phrase"] = options.Phrase
	}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("POST", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.Token{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.Token
	parsed, ok := resp.Result.(models.Token)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// UpdateRecoveryOTP use this endpoint to complete the user password recovery
// process using the 6-digit code that was emailed by
// [createRecoveryOTP](https://appwrite.io/docs/references/cloud/client-web/account#createRecoveryOTP).
// Pass the token's `$id` that createRecoveryOTP returned as **tokenId**,
// along with the **secret** code from the email and the new **password** to
// set. If confirmed, this route will return a 200 status code, the code is
// consumed and the user's password is updated.
//
// The new password must satisfy the project's enabled password policies,
// including custom deny lists. Dictionary entries match the entire password
// case-sensitively; personal-data terms match substrings case-insensitively.
// Personal-data validation runs after token verification against the
// recovered user's ID, name, email, and phone, closing the previous recovery
// gap for profile-based checks. A rejected password leaves the existing
// credentials unchanged and the recovery token usable.
func (srv *Account) UpdateRecoveryOTP(TokenId string, Secret string, Password string) (*models.Token, error) {
	path := "/account/recovery/otp"
	params := map[string]interface{}{}
	params["tokenId"] = TokenId
	params["secret"] = Secret
	params["password"] = Password
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("PUT", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.Token{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.Token
	parsed, ok := resp.Result.(models.Token)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

type ListSessionsOptions struct {
	Total          bool
	enabledSetters map[string]bool
}

func (options ListSessionsOptions) New() *ListSessionsOptions {
	options.enabledSetters = map[string]bool{"Total": false}
	return &options
}

type ListSessionsOption func(*ListSessionsOptions)

func (srv *Account) WithListSessionsTotal(v bool) ListSessionsOption {
	return func(o *ListSessionsOptions) {
		o.Total = v
		o.enabledSetters["Total"] = true
	}
}

// ListSessions get the list of active sessions across different devices for
// the currently logged in user.
func (srv *Account) ListSessions(optionalSetters ...ListSessionsOption) (*models.SessionList, error) {
	path := "/account/sessions"
	options := ListSessionsOptions{}.New()
	for _, opt := range optionalSetters {
		opt(options)
	}
	params := map[string]interface{}{}
	if options.enabledSetters["Total"] {
		params["total"] = options.Total
	}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("GET", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.SessionList{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.SessionList
	parsed, ok := resp.Result.(models.SessionList)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

type DeleteSessionsOptions struct {
	Current        bool
	enabledSetters map[string]bool
}

func (options DeleteSessionsOptions) New() *DeleteSessionsOptions {
	options.enabledSetters = map[string]bool{"Current": false}
	return &options
}

type DeleteSessionsOption func(*DeleteSessionsOptions)

func (srv *Account) WithDeleteSessionsCurrent(v bool) DeleteSessionsOption {
	return func(o *DeleteSessionsOptions) {
		o.Current = v
		o.enabledSetters["Current"] = true
	}
}

// DeleteSessions delete all sessions from the user account and remove any
// sessions cookies from the end client. Pass `current` as false to keep the
// session making the request and sign out of every other session.
func (srv *Account) DeleteSessions(optionalSetters ...DeleteSessionsOption) (*interface{}, error) {
	path := "/account/sessions"
	options := DeleteSessionsOptions{}.New()
	for _, opt := range optionalSetters {
		opt(options)
	}
	params := map[string]interface{}{}
	if options.enabledSetters["Current"] {
		params["current"] = options.Current
	}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("DELETE", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		var parsed interface{}

		err = json.Unmarshal(bytes, &parsed)
		if err != nil {
			return nil, err
		}
		return &parsed, nil
	}
	var parsed interface{}
	parsed, ok := resp.Result.(interface{})
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// CreateAnonymousSession use this endpoint to allow a new user to register an
// anonymous account in your project. This route will also create a new
// session for the user. To allow the new user to convert an anonymous account
// to a normal account, you need to update its [email and
// password](https://appwrite.io/docs/references/cloud/client-web/account#updateEmail)
// or create an [OAuth2
// session](https://appwrite.io/docs/references/cloud/client-web/account#CreateOAuth2Session).
func (srv *Account) CreateAnonymousSession() (*models.Session, error) {
	path := "/account/sessions/anonymous"
	params := map[string]interface{}{}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("POST", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.Session{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.Session
	parsed, ok := resp.Result.(models.Session)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

type CreateEmailPasswordSessionOptions struct {
	Duration       int
	enabledSetters map[string]bool
}

func (options CreateEmailPasswordSessionOptions) New() *CreateEmailPasswordSessionOptions {
	options.enabledSetters = map[string]bool{"Duration": false}
	return &options
}

type CreateEmailPasswordSessionOption func(*CreateEmailPasswordSessionOptions)

func (srv *Account) WithCreateEmailPasswordSessionDuration(v int) CreateEmailPasswordSessionOption {
	return func(o *CreateEmailPasswordSessionOptions) {
		o.Duration = v
		o.enabledSetters["Duration"] = true
	}
}

// CreateEmailPasswordSession allow the user to login into their account by
// providing a valid email and password combination. This route will create a
// new session for the user. Use the optional `duration` parameter to create a
// shorter session, for example when the user doesn't choose "remember me". It
// must be at least 60 seconds and cannot exceed the project maximum session
// length.
//
// A user is limited to 10 active sessions at a time by default. [Learn more
// about session
// limits](https://appwrite.io/docs/authentication-security#limits).
func (srv *Account) CreateEmailPasswordSession(Email string, Password string, optionalSetters ...CreateEmailPasswordSessionOption) (*models.Session, error) {
	path := "/account/sessions/email"
	options := CreateEmailPasswordSessionOptions{}.New()
	for _, opt := range optionalSetters {
		opt(options)
	}
	params := map[string]interface{}{}
	params["email"] = Email
	params["password"] = Password
	if options.enabledSetters["Duration"] {
		params["duration"] = options.Duration
	}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("POST", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.Session{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.Session
	parsed, ok := resp.Result.(models.Session)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

type CreateIdTokenSessionOptions struct {
	Nonce             string
	AccessToken       string
	AccessTokenExpiry int
	Name              string
	enabledSetters    map[string]bool
}

func (options CreateIdTokenSessionOptions) New() *CreateIdTokenSessionOptions {
	options.enabledSetters = map[string]bool{"Nonce": false, "AccessToken": false, "AccessTokenExpiry": false, "Name": false}
	return &options
}

type CreateIdTokenSessionOption func(*CreateIdTokenSessionOptions)

func (srv *Account) WithCreateIdTokenSessionNonce(v string) CreateIdTokenSessionOption {
	return func(o *CreateIdTokenSessionOptions) {
		o.Nonce = v
		o.enabledSetters["Nonce"] = true
	}
}
func (srv *Account) WithCreateIdTokenSessionAccessToken(v string) CreateIdTokenSessionOption {
	return func(o *CreateIdTokenSessionOptions) {
		o.AccessToken = v
		o.enabledSetters["AccessToken"] = true
	}
}
func (srv *Account) WithCreateIdTokenSessionAccessTokenExpiry(v int) CreateIdTokenSessionOption {
	return func(o *CreateIdTokenSessionOptions) {
		o.AccessTokenExpiry = v
		o.enabledSetters["AccessTokenExpiry"] = true
	}
}
func (srv *Account) WithCreateIdTokenSessionName(v string) CreateIdTokenSessionOption {
	return func(o *CreateIdTokenSessionOptions) {
		o.Name = v
		o.enabledSetters["Name"] = true
	}
}

// CreateIdTokenSession allow the user to login to their account using an
// OpenID Connect ID token obtained natively from the OAuth2 provider, for
// example via Google Credential Manager on Android or Sign in with Apple on
// iOS. No browser or redirect is involved: the ID token is verified against
// the provider's published signing keys and a session is created in a single
// request.
//
// Native sign-in is switched on per provider with its nativeEnabled setting.
// It is independent of the browser-based flow's enabled setting, which has no
// effect on this endpoint. The token's audience must match the provider's
// configured client ID or one of its native client IDs; tokens issued for any
// other client ID are rejected. For Sign in with Apple, register your app's
// bundle ID as a native client ID. For Google, the web client ID used by
// Credential Manager is usually the configured client ID; add your Android
// and iOS client IDs as native client IDs if your app requests tokens for
// them.
//
// Pass the raw nonce used when requesting the ID token so it can be validated
// against the token's nonce claim. When signing in with Apple, the nonce is
// required: hash it with SHA-256 before passing it to the Apple SDK, and send
// the raw value here - Apple tokens requested without a nonce are rejected.
// For Google the nonce is optional: it is validated whenever the token
// carries one, and ignored when the provider issued the token without one.
// Apple only returns the user's name on the first authorization, and never
// inside the ID token - capture it on the client and pass it via the name
// parameter.
//
// If there is already an active session, the new session will be attached to
// the logged-in account. If there are no active sessions, the server will
// attempt to look for a user with the same email address as the verified
// email received from the provider and attach the new session to the existing
// user. If no matching user is found - the server will create a new user.
//
// This flow does not return provider refresh tokens. You may pass an access
// token the provider handed your client, along with its lifetime, to store it
// on the session - but Appwrite cannot renew it once it expires. If your app
// needs long-lived access to provider APIs, use the browser-based OAuth2 flow
// instead.
//
// A user is limited to 10 active sessions at a time by default. [Learn more
// about session
// limits](https://appwrite.io/docs/authentication-security#limits).
func (srv *Account) CreateIdTokenSession(Provider string, IdToken string, optionalSetters ...CreateIdTokenSessionOption) (*models.Session, error) {
	path := "/account/sessions/id-token"
	options := CreateIdTokenSessionOptions{}.New()
	for _, opt := range optionalSetters {
		opt(options)
	}
	params := map[string]interface{}{}
	params["provider"] = Provider
	params["idToken"] = IdToken
	if options.enabledSetters["Nonce"] {
		params["nonce"] = options.Nonce
	}
	if options.enabledSetters["AccessToken"] {
		params["accessToken"] = options.AccessToken
	}
	if options.enabledSetters["AccessTokenExpiry"] {
		params["accessTokenExpiry"] = options.AccessTokenExpiry
	}
	if options.enabledSetters["Name"] {
		params["name"] = options.Name
	}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("POST", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.Session{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.Session
	parsed, ok := resp.Result.(models.Session)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

type CreateLDAPSessionOptions struct {
	Duration       int
	enabledSetters map[string]bool
}

func (options CreateLDAPSessionOptions) New() *CreateLDAPSessionOptions {
	options.enabledSetters = map[string]bool{"Duration": false}
	return &options
}

type CreateLDAPSessionOption func(*CreateLDAPSessionOptions)

func (srv *Account) WithCreateLDAPSessionDuration(v int) CreateLDAPSessionOption {
	return func(o *CreateLDAPSessionOptions) {
		o.Duration = v
		o.enabledSetters["Duration"] = true
	}
}

// CreateLDAPSession allow the user to login into their account by providing
// the username and password they use in the project's LDAP directory. The
// directory verifies the password; on the first sign-in an account is created
// from the directory entry, and on later sign-ins the name, email and phone
// follow the directory. This endpoint requires LDAP to be configured and
// enabled for the project. A user is limited to 10 active sessions at a time
// by default. [Learn more about session
// limits](https://appwrite.io/docs/authentication-security#limits).
func (srv *Account) CreateLDAPSession(Username string, Password string, optionalSetters ...CreateLDAPSessionOption) (*models.Session, error) {
	path := "/account/sessions/ldap"
	options := CreateLDAPSessionOptions{}.New()
	for _, opt := range optionalSetters {
		opt(options)
	}
	params := map[string]interface{}{}
	params["username"] = Username
	params["password"] = Password
	if options.enabledSetters["Duration"] {
		params["duration"] = options.Duration
	}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("POST", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.Session{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.Session
	parsed, ok := resp.Result.(models.Session)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// UpdateMagicURLSession use this endpoint to create a session from token.
// Provide the **tokenId** and **secret** parameters from authentication flows
// initiated by token creation: the token's `$id` from email and phone token
// creation, or the `tokenId` and `secret` query parameters a magic URL or
// OAuth2 token redirect adds. A secret only works with its own token.
// **tokenId** replaces the earlier **userId** parameter, which the API still
// accepts in its place.
//
// Deprecated: This API has been deprecated since 1.6.0. Please use `Account.createSession` instead.
func (srv *Account) UpdateMagicURLSession(UserId string, Secret string) (*models.Session, error) {
	path := "/account/sessions/magic-url"
	params := map[string]interface{}{}
	params["userId"] = UserId
	params["secret"] = Secret
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("PUT", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.Session{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.Session
	parsed, ok := resp.Result.(models.Session)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// UpdatePhoneSession use this endpoint to create a session from token.
// Provide the **tokenId** and **secret** parameters from authentication flows
// initiated by token creation: the token's `$id` from email and phone token
// creation, or the `tokenId` and `secret` query parameters a magic URL or
// OAuth2 token redirect adds. A secret only works with its own token.
// **tokenId** replaces the earlier **userId** parameter, which the API still
// accepts in its place.
//
// Deprecated: This API has been deprecated since 1.6.0. Please use `Account.createSession` instead.
func (srv *Account) UpdatePhoneSession(UserId string, Secret string) (*models.Session, error) {
	path := "/account/sessions/phone"
	params := map[string]interface{}{}
	params["userId"] = UserId
	params["secret"] = Secret
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("PUT", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.Session{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.Session
	parsed, ok := resp.Result.(models.Session)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// CreateSession use this endpoint to create a session from token. Provide the
// **tokenId** and **secret** parameters from authentication flows initiated
// by token creation: the token's `$id` from email and phone token creation,
// or the `tokenId` and `secret` query parameters a magic URL or OAuth2 token
// redirect adds. A secret only works with its own token. **tokenId** replaces
// the earlier **userId** parameter, which the API still accepts in its place.
func (srv *Account) CreateSession(TokenId string, Secret string) (*models.Session, error) {
	path := "/account/sessions/token"
	params := map[string]interface{}{}
	params["tokenId"] = TokenId
	params["secret"] = Secret
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("POST", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.Session{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.Session
	parsed, ok := resp.Result.(models.Session)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// GetSession use this endpoint to get a logged in user's session using a
// Session ID. Inputting 'current' will return the current session being used.
func (srv *Account) GetSession(SessionId string) (*models.Session, error) {
	if SessionId == "" {
		return nil, errors.New("Missing required parameter: \"sessionId\"")
	}

	r := strings.NewReplacer("{sessionId}", client.EncodePath(SessionId))
	path := r.Replace("/account/sessions/{sessionId}")
	params := map[string]interface{}{}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("GET", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.Session{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.Session
	parsed, ok := resp.Result.(models.Session)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// UpdateSession use this endpoint to extend a session's length. Extending a
// session is useful when session expiry is short. If the session was created
// using an OAuth provider, this endpoint refreshes the access token from the
// provider.
func (srv *Account) UpdateSession(SessionId string) (*models.Session, error) {
	if SessionId == "" {
		return nil, errors.New("Missing required parameter: \"sessionId\"")
	}

	r := strings.NewReplacer("{sessionId}", client.EncodePath(SessionId))
	path := r.Replace("/account/sessions/{sessionId}")
	params := map[string]interface{}{}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("PATCH", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.Session{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.Session
	parsed, ok := resp.Result.(models.Session)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// DeleteSession logout the user. Use 'current' as the session ID to logout on
// this device, use a session ID to logout on another device. If you're
// looking to logout the user on all devices, use [Delete
// Sessions](https://appwrite.io/docs/references/cloud/client-web/account#deleteSessions)
// instead.
func (srv *Account) DeleteSession(SessionId string) (*interface{}, error) {
	if SessionId == "" {
		return nil, errors.New("Missing required parameter: \"sessionId\"")
	}

	r := strings.NewReplacer("{sessionId}", client.EncodePath(SessionId))
	path := r.Replace("/account/sessions/{sessionId}")
	params := map[string]interface{}{}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("DELETE", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		var parsed interface{}

		err = json.Unmarshal(bytes, &parsed)
		if err != nil {
			return nil, err
		}
		return &parsed, nil
	}
	var parsed interface{}
	parsed, ok := resp.Result.(interface{})
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// UpdateStatus block the currently logged in user account. Behind the scene,
// the user record is not deleted but permanently blocked from any access. To
// completely delete a user, use the Users API instead.
func (srv *Account) UpdateStatus() (*models.User, error) {
	path := "/account/status"
	params := map[string]interface{}{}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("PATCH", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.User{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.User
	parsed, ok := resp.Result.(models.User)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

type CreateEmailTokenOptions struct {
	Phrase         bool
	enabledSetters map[string]bool
}

func (options CreateEmailTokenOptions) New() *CreateEmailTokenOptions {
	options.enabledSetters = map[string]bool{"Phrase": false}
	return &options
}

type CreateEmailTokenOption func(*CreateEmailTokenOptions)

func (srv *Account) WithCreateEmailTokenPhrase(v bool) CreateEmailTokenOption {
	return func(o *CreateEmailTokenOptions) {
		o.Phrase = v
		o.enabledSetters["Phrase"] = true
	}
}

// CreateEmailToken sends the user an email with a secret key for creating a
// session. If the email address has never been used, a **new account is
// created** using the provided `userId`, or a random ID when it is omitted.
// Otherwise, the existing account keeps its own ID, and the response doesn't
// reveal whether the address has an account. Then, the user will receive an
// email with the one-time password. Pass the returned token's `$id` as
// **tokenId**, with the secret, in a request to the [POST
// /v1/account/sessions/token](https://appwrite.io/docs/references/cloud/client-web/account#createSession)
// endpoint to complete the login process. The secret sent to the user's email
// is valid for 15 minutes.
//
// A user is limited to 10 active sessions at a time by default. [Learn more
// about session
// limits](https://appwrite.io/docs/authentication-security#limits).
func (srv *Account) CreateEmailToken(UserId string, Email string, optionalSetters ...CreateEmailTokenOption) (*models.Token, error) {
	path := "/account/tokens/email"
	options := CreateEmailTokenOptions{}.New()
	for _, opt := range optionalSetters {
		opt(options)
	}
	params := map[string]interface{}{}
	params["userId"] = UserId
	params["email"] = Email
	if options.enabledSetters["Phrase"] {
		params["phrase"] = options.Phrase
	}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("POST", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.Token{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.Token
	parsed, ok := resp.Result.(models.Token)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

type CreateMagicURLTokenOptions struct {
	Url            string
	Phrase         bool
	enabledSetters map[string]bool
}

func (options CreateMagicURLTokenOptions) New() *CreateMagicURLTokenOptions {
	options.enabledSetters = map[string]bool{"Url": false, "Phrase": false}
	return &options
}

type CreateMagicURLTokenOption func(*CreateMagicURLTokenOptions)

func (srv *Account) WithCreateMagicURLTokenUrl(v string) CreateMagicURLTokenOption {
	return func(o *CreateMagicURLTokenOptions) {
		o.Url = v
		o.enabledSetters["Url"] = true
	}
}
func (srv *Account) WithCreateMagicURLTokenPhrase(v bool) CreateMagicURLTokenOption {
	return func(o *CreateMagicURLTokenOptions) {
		o.Phrase = v
		o.enabledSetters["Phrase"] = true
	}
}

// CreateMagicURLToken sends the user an email with a secret key for creating
// a session. If the email address has never been used, a new user is created
// with the provided `userId`, or a random ID when it is omitted. Otherwise,
// the existing account keeps its own ID, and the response doesn't reveal
// whether the address has an account. When the user clicks the link in the
// email, the user is redirected back to the URL you provided with the
// `tokenId` and `secret` values attached to the URL query string. Pass them
// as **tokenId** and **secret** to submit a request to the [POST
// /v1/account/sessions/token](https://appwrite.io/docs/references/cloud/client-web/account#createSession)
// endpoint to complete the login process. The link sent to the user's email
// address is valid for 1 hour.
//
// A user is limited to 10 active sessions at a time by default. [Learn more
// about session
// limits](https://appwrite.io/docs/authentication-security#limits).
func (srv *Account) CreateMagicURLToken(UserId string, Email string, optionalSetters ...CreateMagicURLTokenOption) (*models.Token, error) {
	path := "/account/tokens/magic-url"
	options := CreateMagicURLTokenOptions{}.New()
	for _, opt := range optionalSetters {
		opt(options)
	}
	params := map[string]interface{}{}
	params["userId"] = UserId
	params["email"] = Email
	if options.enabledSetters["Url"] {
		params["url"] = options.Url
	}
	if options.enabledSetters["Phrase"] {
		params["phrase"] = options.Phrase
	}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("POST", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.Token{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.Token
	parsed, ok := resp.Result.(models.Token)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

type CreateOAuth2TokenOptions struct {
	Success        string
	Failure        string
	Scopes         []string
	State          string
	enabledSetters map[string]bool
}

func (options CreateOAuth2TokenOptions) New() *CreateOAuth2TokenOptions {
	options.enabledSetters = map[string]bool{"Success": false, "Failure": false, "Scopes": false, "State": false}
	return &options
}

type CreateOAuth2TokenOption func(*CreateOAuth2TokenOptions)

func (srv *Account) WithCreateOAuth2TokenSuccess(v string) CreateOAuth2TokenOption {
	return func(o *CreateOAuth2TokenOptions) {
		o.Success = v
		o.enabledSetters["Success"] = true
	}
}
func (srv *Account) WithCreateOAuth2TokenFailure(v string) CreateOAuth2TokenOption {
	return func(o *CreateOAuth2TokenOptions) {
		o.Failure = v
		o.enabledSetters["Failure"] = true
	}
}
func (srv *Account) WithCreateOAuth2TokenScopes(v []string) CreateOAuth2TokenOption {
	return func(o *CreateOAuth2TokenOptions) {
		o.Scopes = v
		o.enabledSetters["Scopes"] = true
	}
}
func (srv *Account) WithCreateOAuth2TokenState(v string) CreateOAuth2TokenOption {
	return func(o *CreateOAuth2TokenOptions) {
		o.State = v
		o.enabledSetters["State"] = true
	}
}

// CreateOAuth2Token allow the user to login to their account using the OAuth2
// provider of their choice. Each OAuth2 provider should be enabled from the
// Appwrite console first. Use the success and failure arguments to provide a
// redirect URL's back to your app when login is completed.
//
// If authentication succeeds, `userId` and `secret` of a token will be
// appended to the success URL as query parameters. These can be used to
// create a new session using the [Create
// session](https://appwrite.io/docs/references/cloud/client-web/account#createSession)
// endpoint.
//
// If there is already an active session, the OAuth2 identity is attached to
// the logged-in account and that session stays active until the token is
// exchanged for a new one.
//
// A user is limited to 10 active sessions at a time by default. [Learn more
// about session
// limits](https://appwrite.io/docs/authentication-security#limits).
func (srv *Account) CreateOAuth2Token(Provider string, optionalSetters ...CreateOAuth2TokenOption) (*bool, error) {
	r := strings.NewReplacer("{provider}", client.EncodePath(Provider))
	path := r.Replace("/account/tokens/oauth2/{provider}")
	options := CreateOAuth2TokenOptions{}.New()
	for _, opt := range optionalSetters {
		opt(options)
	}
	params := map[string]interface{}{}
	if options.enabledSetters["Success"] {
		params["success"] = options.Success
	}
	if options.enabledSetters["Failure"] {
		params["failure"] = options.Failure
	}
	if options.enabledSetters["Scopes"] {
		params["scopes"] = options.Scopes
	}
	if options.enabledSetters["State"] {
		params["state"] = options.State
	}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["accept"] = "text/html"

	resp, err := srv.client.Call("GET", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		var parsed bool

		err = json.Unmarshal(bytes, &parsed)
		if err != nil {
			return nil, err
		}
		return &parsed, nil
	}
	var parsed bool
	parsed, ok := resp.Result.(bool)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// CreatePasskeyToken start signing in with a passkey. No email or user ID is
// needed: pass the returned `publicKey` options to
// `navigator.credentials.get()` and the user picks one of their passkeys.
// Then call [Update passkey
// token](/docs/references/cloud/client-web/account#updatePasskeyToken) with
// the credential to receive a token, and exchange it with [Create
// session](/docs/references/cloud/client-web/account#createSession). The
// challenge expires after 5 minutes.
func (srv *Account) CreatePasskeyToken() (*models.PasskeyChallenge, error) {
	path := "/account/tokens/passkey"
	params := map[string]interface{}{}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("POST", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.PasskeyChallenge{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.PasskeyChallenge
	parsed, ok := resp.Result.(models.PasskeyChallenge)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// UpdatePasskeyToken complete a passkey sign-in started with [Create passkey
// token](/docs/references/cloud/client-web/account#createPasskeyToken). Pass
// the challenge ID and the JSON form of the credential returned by
// `navigator.credentials.get()`, for example `credential.toJSON()`. The
// returned token includes its secret and expires after 1 minute: exchange it
// for a session with [Create
// session](/docs/references/cloud/client-web/account#createSession). Passkeys
// require user verification, so the session also satisfies MFA. Each
// challenge can only be used once.
func (srv *Account) UpdatePasskeyToken(ChallengeId string, Credential interface{}) (*models.TokenSecret, error) {
	path := "/account/tokens/passkey"
	params := map[string]interface{}{}
	params["challengeId"] = ChallengeId
	params["credential"] = Credential
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("PUT", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.TokenSecret{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.TokenSecret
	parsed, ok := resp.Result.(models.TokenSecret)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// CreatePhoneToken sends the user an SMS with a secret key for creating a
// session. If the phone number has never been used, a new user is created
// with the provided `userId`, or a random ID when it is omitted. Otherwise,
// the existing account keeps its own ID, and the response doesn't reveal
// whether the number has an account. Pass the returned token's `$id` as
// **tokenId**, with the secret, in a request to the [POST
// /v1/account/sessions/token](https://appwrite.io/docs/references/cloud/client-web/account#createSession)
// endpoint to complete the login process. The secret sent to the user's phone
// is valid for 15 minutes.
//
// A user is limited to 10 active sessions at a time by default. [Learn more
// about session
// limits](https://appwrite.io/docs/authentication-security#limits).
func (srv *Account) CreatePhoneToken(UserId string, Phone string) (*models.Token, error) {
	path := "/account/tokens/phone"
	params := map[string]interface{}{}
	params["userId"] = UserId
	params["phone"] = Phone
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("POST", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.Token{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.Token
	parsed, ok := resp.Result.(models.Token)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// CreateEmailVerification use this endpoint to send a verification message to
// your user email address to confirm they are the valid owners of that
// address. Both the **userId** and **secret** arguments will be passed as
// query parameters to the URL you have provided to be attached to the
// verification email. The provided URL should redirect the user back to your
// app and allow you to complete the verification process by verifying both
// the **userId** and **secret** parameters. Learn more about how to [complete
// the verification
// process](https://appwrite.io/docs/references/cloud/client-web/account#updateVerification).
// The verification link sent to the user's email address is valid for 7 days.
//
// Please note that in order to avoid a [Redirect
// Attack](https://github.com/OWASP/CheatSheetSeries/blob/master/cheatsheets/Unvalidated_Redirects_and_Forwards_Cheat_Sheet.md),
// the only valid redirect URLs are the ones from domains you have set when
// adding your platforms in the console interface.
func (srv *Account) CreateEmailVerification(Url string) (*models.Token, error) {
	path := "/account/verifications/email"
	params := map[string]interface{}{}
	params["url"] = Url
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("POST", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.Token{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.Token
	parsed, ok := resp.Result.(models.Token)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// CreateVerification use this endpoint to send a verification message to your
// user email address to confirm they are the valid owners of that address.
// Both the **userId** and **secret** arguments will be passed as query
// parameters to the URL you have provided to be attached to the verification
// email. The provided URL should redirect the user back to your app and allow
// you to complete the verification process by verifying both the **userId**
// and **secret** parameters. Learn more about how to [complete the
// verification
// process](https://appwrite.io/docs/references/cloud/client-web/account#updateVerification).
// The verification link sent to the user's email address is valid for 7 days.
//
// Please note that in order to avoid a [Redirect
// Attack](https://github.com/OWASP/CheatSheetSeries/blob/master/cheatsheets/Unvalidated_Redirects_and_Forwards_Cheat_Sheet.md),
// the only valid redirect URLs are the ones from domains you have set when
// adding your platforms in the console interface.
//
// Deprecated: This API has been deprecated since 1.8.0. Please use `Account.createEmailVerification` instead.
func (srv *Account) CreateVerification(Url string) (*models.Token, error) {
	path := "/account/verifications/email"
	params := map[string]interface{}{}
	params["url"] = Url
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("POST", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.Token{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.Token
	parsed, ok := resp.Result.(models.Token)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// UpdateEmailVerification use this endpoint to complete the user email
// verification process. Use both the **userId** and **secret** parameters
// that were attached to your app URL to verify the user email ownership. If
// confirmed this route will return a 200 status code.
func (srv *Account) UpdateEmailVerification(UserId string, Secret string) (*models.Token, error) {
	path := "/account/verifications/email"
	params := map[string]interface{}{}
	params["userId"] = UserId
	params["secret"] = Secret
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("PUT", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.Token{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.Token
	parsed, ok := resp.Result.(models.Token)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// UpdateVerification use this endpoint to complete the user email
// verification process. Use both the **userId** and **secret** parameters
// that were attached to your app URL to verify the user email ownership. If
// confirmed this route will return a 200 status code.
//
// Deprecated: This API has been deprecated since 1.8.0. Please use `Account.updateEmailVerification` instead.
func (srv *Account) UpdateVerification(UserId string, Secret string) (*models.Token, error) {
	path := "/account/verifications/email"
	params := map[string]interface{}{}
	params["userId"] = UserId
	params["secret"] = Secret
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("PUT", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.Token{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.Token
	parsed, ok := resp.Result.(models.Token)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

type CreateEmailVerificationOTPOptions struct {
	Phrase         bool
	enabledSetters map[string]bool
}

func (options CreateEmailVerificationOTPOptions) New() *CreateEmailVerificationOTPOptions {
	options.enabledSetters = map[string]bool{"Phrase": false}
	return &options
}

type CreateEmailVerificationOTPOption func(*CreateEmailVerificationOTPOptions)

func (srv *Account) WithCreateEmailVerificationOTPPhrase(v bool) CreateEmailVerificationOTPOption {
	return func(o *CreateEmailVerificationOTPOptions) {
		o.Phrase = v
		o.enabledSetters["Phrase"] = true
	}
}

// CreateEmailVerificationOTP use this endpoint to send a 6-digit verification
// code to the currently logged in user's email address. Unlike
// [createEmailVerification](https://appwrite.io/docs/references/cloud/client-web/account#createEmailVerification),
// this method requires no redirect URL, which makes it suitable for mobile
// and desktop apps that cannot host a verification page. Learn more about how
// to [complete the verification
// process](https://appwrite.io/docs/references/cloud/client-web/account#updateEmailVerificationOTP).
// The code sent to the user's email address is valid for 15 minutes.
//
// Enable the **phrase** parameter to include a randomly generated security
// phrase in both the email and the response. Showing that phrase in your app
// lets the user confirm the email genuinely came from your request, which
// helps protect against phishing.
func (srv *Account) CreateEmailVerificationOTP(optionalSetters ...CreateEmailVerificationOTPOption) (*models.Token, error) {
	path := "/account/verifications/email/otp"
	options := CreateEmailVerificationOTPOptions{}.New()
	for _, opt := range optionalSetters {
		opt(options)
	}
	params := map[string]interface{}{}
	if options.enabledSetters["Phrase"] {
		params["phrase"] = options.Phrase
	}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("POST", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.Token{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.Token
	parsed, ok := resp.Result.(models.Token)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// UpdateEmailVerificationOTP use this endpoint to complete the user email
// verification process using the 6-digit code that was emailed by
// [createEmailVerificationOTP](https://appwrite.io/docs/references/cloud/client-web/account#createEmailVerificationOTP).
// Pass the **userId** of the user being verified along with the **secret**
// code from the email. If confirmed, this route will return a 200 status code
// and the code is consumed.
func (srv *Account) UpdateEmailVerificationOTP(UserId string, Secret string) (*models.Token, error) {
	path := "/account/verifications/email/otp"
	params := map[string]interface{}{}
	params["userId"] = UserId
	params["secret"] = Secret
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("PUT", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.Token{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.Token
	parsed, ok := resp.Result.(models.Token)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// CreatePhoneVerification use this endpoint to send a verification SMS to the
// currently logged in user. This endpoint is meant for use after updating a
// user's phone number using the
// [accountUpdatePhone](https://appwrite.io/docs/references/cloud/client-web/account#updatePhone)
// endpoint. Learn more about how to [complete the verification
// process](https://appwrite.io/docs/references/cloud/client-web/account#updatePhoneVerification).
// The verification code sent to the user's phone number is valid for 15
// minutes.
func (srv *Account) CreatePhoneVerification() (*models.Token, error) {
	path := "/account/verifications/phone"
	params := map[string]interface{}{}
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("POST", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.Token{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.Token
	parsed, ok := resp.Result.(models.Token)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}

// UpdatePhoneVerification use this endpoint to complete the user phone
// verification process. Use the **userId** and **secret** that were sent to
// your user's phone number to verify the user email ownership. If confirmed
// this route will return a 200 status code.
func (srv *Account) UpdatePhoneVerification(UserId string, Secret string) (*models.Token, error) {
	path := "/account/verifications/phone"
	params := map[string]interface{}{}
	params["userId"] = UserId
	params["secret"] = Secret
	headers := map[string]interface{}{}
	headers["X-Appwrite-Project"] = srv.client.Config["project"]
	headers["content-type"] = "application/json"
	headers["accept"] = "application/json"

	resp, err := srv.client.Call("PUT", path, headers, params)
	if err != nil {
		return nil, err
	}
	if strings.HasPrefix(resp.Type, "application/json") {
		bytes, err := client.ResponseBody(resp)
		if err != nil {
			return nil, err
		}

		parsed := models.Token{}.New(bytes)

		err = json.Unmarshal(bytes, parsed)
		if err != nil {
			return nil, err
		}

		return parsed, nil
	}
	var parsed models.Token
	parsed, ok := resp.Result.(models.Token)
	if !ok {
		return nil, errors.New("unexpected response type")
	}
	return &parsed, nil

}
