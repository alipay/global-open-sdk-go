package defaultAlipayClient

const SDKVersion = "1.5.11"

func sdkUserAgent() string {
	return "global-open-sdk-go/" + SDKVersion
}
