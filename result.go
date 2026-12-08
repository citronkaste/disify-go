package disify

// Result is the outcome of one email or domain check. Check Format first: a
// result with Format false can omit the later fields. Pointer fields are nil
// when the API left them out; a nil Disposable in a valid-format result is an
// unexpected response, not a negative verdict. The API adds fields over time,
// and unknown ones are ignored.
type Result struct {
	Format     bool     `json:"format"`
	Domain     string   `json:"domain,omitempty"`
	Disposable *bool    `json:"disposable,omitempty"`
	DNS        *bool    `json:"dns,omitempty"`
	Whitelist  *bool    `json:"whitelist,omitempty"`
	Alias      *bool    `json:"alias,omitempty"`
	Confidence *int     `json:"confidence,omitempty"`
	Signals    []string `json:"signals,omitempty"`
	Role       *bool    `json:"role,omitempty"`
	Free       *bool    `json:"free,omitempty"`

	TypoSuggestion string      `json:"typo_suggestion,omitempty"`
	DomainInfo     *DomainInfo `json:"domain_info,omitempty"`
	MXInfo         []string    `json:"mx_info,omitempty"`

	// Forwarding is present on paid valid-format checks only.
	Forwarding *Forwarding `json:"forwarding,omitempty"`
	// Blocked is present on paid valid-format checks only. True: disposable or
	// a rejected relay. Nil: absent or inconclusive, never an allow verdict.
	Blocked *bool `json:"blocked,omitempty"`

	EmailAuth           *EmailAuth `json:"email_auth,omitempty"`
	DomainAge           *DomainAge `json:"domain_age,omitempty"`
	InboxProvider       string     `json:"inbox_provider,omitempty"`
	DeliverabilityScore *int       `json:"deliverability_score,omitempty"`
	SpamTrap            *SpamTrap  `json:"spam_trap,omitempty"`

	RequiresUpgrade                []string `json:"requires_upgrade,omitempty"`
	UpgradeURL                     string   `json:"upgrade_url,omitempty"`
	UpgradeMessage                 string   `json:"upgrade_message,omitempty"`
	UnsupportedFeatures            []string `json:"unsupported_features,omitempty"`
	UnsupportedMessage             string   `json:"unsupported_message,omitempty"`
	TemporarilyUnavailableFeatures []string `json:"temporarily_unavailable_features,omitempty"`
}

// DomainInfo describes the checked domain.
type DomainInfo struct {
	TLD          string  `json:"tld"`
	IsSubdomain  bool    `json:"is_subdomain"`
	ParentDomain *string `json:"parent_domain"`
}

// Forwarding reports privacy relay detection. Detected is true for a known
// relay, false for no known match and nil when inconclusive.
type Forwarding struct {
	Detected  *bool   `json:"detected"`
	Type      *string `json:"type"`
	Provider  *string `json:"provider"`
	MatchedBy *string `json:"matched_by"`
}

// EmailAuth holds the email authentication records of a paid check.
type EmailAuth struct {
	// SPF summarises the record's all policy; it does not evaluate a sending IP.
	SPF       string  `json:"spf,omitempty"`
	SPFRecord *string `json:"spf_record"`
	// DKIMConfigured false does not rule out selectors that were not probed.
	DKIMConfigured     *bool    `json:"dkim_configured,omitempty"`
	DKIMSelectorsFound []string `json:"dkim_selectors_found,omitempty"`
	DMARC              *DMARC   `json:"dmarc,omitempty"`
}

// DMARC is the parsed DMARC record.
type DMARC struct {
	Record          *string `json:"record"`
	Policy          string  `json:"policy"`
	SubdomainPolicy string  `json:"subdomain_policy,omitempty"`
	Pct             *int    `json:"pct,omitempty"`
	RUA             string  `json:"rua,omitempty"`
	RUF             string  `json:"ruf,omitempty"`
	ADKIM           string  `json:"adkim,omitempty"`
	ASPF            string  `json:"aspf,omitempty"`
}

// DomainAge is the registration age of the domain.
type DomainAge struct {
	AgeDays    int    `json:"age_days"`
	Registered string `json:"registered"`
	Fresh      bool   `json:"fresh"`
}

// SpamTrap reports a known spam trap match.
type SpamTrap struct {
	IsTrap bool    `json:"is_trap"`
	Type   *string `json:"type"`
	Reason *string `json:"reason"`
}
