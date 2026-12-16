package plivo

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBrand_List(t *testing.T) {
	expectResponse("brandListResponse.json", 200)
	assert := require.New(t)
	resp, err := client.Brand.List(BrandListParams{Limit: 2, Offset: 0})
	assert.NotNil(resp)
	assert.Nil(err)
	assert.NotEmpty(resp.BrandResponse[0].BrandID)
	cl := client.httpClient
	client.httpClient = nil
	brandType := "PRIVATE_PROFIT"
	status := "VERIFIED"
	resp, err = client.Brand.List(BrandListParams{Type: &brandType, Status: &status})
	assert.NotNil(err)
	assert.Nil(resp)
	client.httpClient = cl

	assertRequest(t, "GET", "10dlc/Brand")
}

func TestBrand_Get(t *testing.T) {
	expectResponse("brandGetResponse.json", 200)
	BrandID := "BRPXS6E"
	assert := require.New(t)
	brand, err := client.Brand.Get(BrandID)
	assert.NotNil(brand)
	assert.Nil(err)
	assert.Equal(BrandID, brand.Brand.BrandID)
	assert.NotEmpty(brand.ApiID)

	cl := client.httpClient
	client.httpClient = nil
	brand, err = client.Brand.Get(BrandID)
	assert.NotNil(err)
	assert.Nil(brand)
	client.httpClient = cl

	assertRequest(t, "GET", "10dlc/Brand/%s", BrandID)
}

func TestBrand_Create(t *testing.T) {
	expectResponse("brandCreationResponse.json", 200)
	assert := require.New(t)
	resp, err := client.Brand.Create(BrandCreationParams{
		BrandAlias:  "brand name sample",
		Type:        "STARTER",
		ProfileUUID: "201faedc-7df9-4840-9ab1-3997ce3f7cf4",
	})
	assert.NotNil(resp)
	assert.Nil(err)
	assert.NotEmpty(resp.ApiID)
	assert.NotEmpty(resp.BrandID)
	cl := client.httpClient
	client.httpClient = nil
	resp, err = client.Brand.Create(BrandCreationParams{
		BrandAlias:  "brand name sample",
		Type:        "STARTER",
		ProfileUUID: "201faedc-7df9-4840-9ab1-3997ce3f7cf4",
	})
	assert.NotNil(err)
	assert.Nil(resp)
	client.httpClient = cl

	assertRequest(t, "POST", "10dlc/Brand")
}


func TestBrand_Usecase(t *testing.T) {
	expectResponse("brandUsecaseResponse.json", 200)
	assert := require.New(t)
	BrandID := "BPL3KN9"
	resp, err := client.Brand.Usecases(BrandID)
	assert.NotNil(resp)
	assert.Nil(err)
	assert.NotEmpty(resp.Usecases[0].Code)

	cl := client.httpClient
	client.httpClient = nil
	resp, err = client.Brand.Usecases(BrandID)
	assert.NotNil(err)
	assert.Nil(resp)
	client.httpClient = cl

	assertRequest(t, "GET", "10dlc/Brand/%s/usecases", BrandID)
}

func TestBrand_Delete(t *testing.T) {
	expectResponse("brandDeleteResponse.json", 200)
	BrandID := "BRPXS6E"
	assert := require.New(t)
	brand, err := client.Brand.Delete(BrandID)
	assert.NotNil(brand)
	assert.Nil(err)
	assert.Equal(BrandID, brand.BrandID)
	assert.NotEmpty(brand.ApiID)

	cl := client.httpClient
	client.httpClient = nil
	brand, err = client.Brand.Delete(BrandID)
	assert.NotNil(err)
	assert.Nil(brand)
	client.httpClient = cl

	assertRequest(t, "DELETE", "10dlc/Brand/%s", BrandID)
}

func TestBrand_TriggerAuthplus(t *testing.T) {
	expectResponse("brandTriggerAuthplusResponse.json", 200)
	assert := require.New(t)
	BrandID := "BRPXS6E"
	resp, err := client.Brand.TriggerAuthplus(BrandID, BrandAuthplusParams{BusinessContactEmail: "jane.doe@example.com"})
	assert.Nil(err)
	assert.NotEmpty(resp.ApiID)
	assert.NotEmpty(resp.Message)
	assert.Equal("INITIATED", resp.AuthplusStatus)
	assertRequest(t, "POST", "10dlc/Brand/%s/authplus", BrandID)
	assert.JSONEq(`{"business_contact_email": "jane.doe@example.com"}`, requestBody)

	// Without an email, none is sent and the API uses the profile's.
	_, err = client.Brand.TriggerAuthplus(BrandID, BrandAuthplusParams{})
	assert.Nil(err)
	assert.JSONEq(`{}`, requestBody)

	cl := client.httpClient
	client.httpClient = nil
	resp, err = client.Brand.TriggerAuthplus(BrandID, BrandAuthplusParams{})
	assert.NotNil(err)
	assert.Nil(resp)
	client.httpClient = cl
}

func TestBrand_ResendAuthplus(t *testing.T) {
	expectResponse("brandResendAuthplusResponse.json", 200)
	assert := require.New(t)
	BrandID := "BRPXS6E"
	resp, err := client.Brand.ResendAuthplus(BrandID)
	assert.Nil(err)
	assert.NotEmpty(resp.ApiID)
	assert.Equal("Verification email sent.", resp.Message)
	assertRequest(t, "POST", "10dlc/Brand/%s/authplus/resend", BrandID)
	assert.Empty(requestBody)

	cl := client.httpClient
	client.httpClient = nil
	resp, err = client.Brand.ResendAuthplus(BrandID)
	assert.NotNil(err)
	assert.Nil(resp)
	client.httpClient = cl
}

func TestBrand_AuthplusFields(t *testing.T) {
	assert := require.New(t)
	expectResponse("brandGetResponse.json", 200)
	brand, err := client.Brand.Get("BRPXS6E")
	assert.Nil(err)
	assert.Equal("COMPLETED", brand.Brand.AuthplusStatus)
	assert.Equal("jane.doe@example.com", brand.Brand.BusinessContactEmail)

	expectResponse("brandListResponse.json", 200)
	brands, err := client.Brand.List(BrandListParams{})
	assert.Nil(err)
	assert.Equal("COMPLETED", brands.BrandResponse[0].AuthplusStatus)
	assert.Equal("jane.doe@example.com", brands.BrandResponse[0].BusinessContactEmail)
	assert.Equal("BNOOLMO", brands.BrandResponse[1].BrandID)
	assert.Empty(brands.BrandResponse[1].AuthplusStatus)
	assert.Empty(brands.BrandResponse[1].BusinessContactEmail)
}

func TestBrand_ListFiltersByAuthplusStatus(t *testing.T) {
	expectResponse("brandListResponse.json", 200)
	assert := require.New(t)
	authplusStatus := "REQUIRED,FAILED"
	_, err := client.Brand.List(BrandListParams{AuthplusStatus: &authplusStatus})
	assert.Nil(err)
	assertRequest(t, "GET", "10dlc/Brand")
	assert.Equal("REQUIRED,FAILED", requestUrl.Query().Get("authplus_status"))

	_, err = client.Brand.List(BrandListParams{})
	assert.Nil(err)
	assert.NotContains(requestUrl.Query(), "authplus_status")
}

func TestBrand_AuthplusRefused(t *testing.T) {
	expectResponse("", 409)
	expectedResponse = `{"api_id": "e1474046-0723-11ed-ab02-0242ac110004", "error": "Auth+ is already completed for this brand."}`
	assert := require.New(t)
	_, err := client.Brand.TriggerAuthplus("BRPXS6E", BrandAuthplusParams{})
	assert.NotNil(err)
	assert.Contains(err.Error(), "Auth+ is already completed for this brand.")
	_, err = client.Brand.ResendAuthplus("BRPXS6E")
	assert.NotNil(err)
	assert.Contains(err.Error(), "Auth+ is already completed for this brand.")
}
