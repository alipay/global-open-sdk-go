package model

type CardPaymentMethodDetail struct {
	SupportedBrands             []string  `json:"supportedBrands,omitempty"`
	CardToken                   string    `json:"cardToken,omitempty"`
	CardNo                      string    `json:"cardNo,omitempty"`
	Brand                       CardBrand `json:"brand,omitempty"`
	SelectedCardBrand           CardBrand `json:"selectedCardBrand,omitempty"`
	CardIssuer                  string    `json:"cardIssuer,omitempty"`
	CountryIssue                string    `json:"countryIssue,omitempty"`
	InstUserName                *UserName `json:"instUserName,omitempty"`
	ExpiryYear                  string    `json:"expiryYear,omitempty"`
	ExpiryMonth                 string    `json:"expiryMonth,omitempty"`
	BillingAddress              *Address  `json:"billingAddress,omitempty"`
	Mask                        string    `json:"mask,omitempty"`
	Last4                       string    `json:"last4,omitempty"`
	PaymentMethodDetailMetadata string    `json:"paymentMethodDetailMetadata,omitempty"`
	MaskedCardNo                string    `json:"maskedCardNo,omitempty"`
	// Fingerprint is stable for the same card and merchant: 64 lowercase hexadecimal characters. Returned on success when card details are available; otherwise omitted, never null.
	Fingerprint        string `json:"fingerprint,omitempty"`
	AuthenticationFlow string `json:"authenticationFlow,omitempty"`
	// Funding is the card funding type: DEBIT, CREDIT, PREPAID, or CHARGE. Unknown funding can be null in JSON; consumers must tolerate null and future strings.
	Funding        string `json:"funding,omitempty"`
	AvsResultRaw   string `json:"avsResultRaw,omitempty"`
	CvvResultRaw   string `json:"cvvResultRaw,omitempty"`
	Bin            string `json:"bin,omitempty"`
	IssuerName     string `json:"issuerName,omitempty"`
	IssuingCountry string `json:"issuingCountry,omitempty"`
	LastFour       string `json:"lastFour,omitempty"`
	// CardholderName is the cardholder name. First and last names can be null in JSON when only a full name is provided.
	CardholderName              *UserName `json:"cardholderName,omitempty"`
	Cvv                         string    `json:"cvv,omitempty"`
	DateOfBirth                 string    `json:"dateOfBirth,omitempty"`
	BusinessNo                  string    `json:"businessNo,omitempty"`
	CardPasswordDigest          string    `json:"cardPasswordDigest,omitempty"`
	Cpf                         string    `json:"cpf,omitempty"`
	PayerEmail                  string    `json:"payerEmail,omitempty"`
	NetworkTransactionId        string    `json:"networkTransactionId,omitempty"`
	Is3DSAuthentication         bool      `json:"is3DSAuthentication,omitempty"`
	Request3DS                  string    `json:"request3DS,omitempty"`
	ScaExemptionIndicator       string    `json:"scaExemptionIndicator,omitempty"`
	EnableAuthenticationUpgrade string    `json:"enableAuthenticationUpgrade,omitempty"`
	MpiData                     *MpiData  `json:"mpiData,omitempty"`
	// CardBin is the first six or eight digits of the card number, up to eight characters.
	CardBin string `json:"cardBin,omitempty"`
}
