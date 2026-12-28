package cli_test

import (
	"fmt"
	"io"
	"net/http"
	"net/url"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/jathanism/okapi"
	"github.com/jathanism/okapi/cli"
)

type queryClient struct {
	uri string
}

func (c *queryClient) RequestJSON(_ string, uri string, _ io.Reader, _ any, _ map[string][]string) (*http.Response, error) {
	c.uri = uri
	return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
}

var _ = Describe("OpenApiCli raw parameter values", func() {
	const doc = `openapi: 3.0.3
info: {title: t, version: "1"}
paths:
  /thing:
    get:
      operationId: x_get
      parameters:
        - name: filter
          in: query
          required: true
          %s
      responses: {"200": {description: ok}}
`
	DescribeTable("sends the supplied value as a single query parameter", func(def, paramType string) {
		api, err := new(openapi.OpenApi).NewFromBytes([]byte(fmt.Sprintf(doc, def)))
		Expect(err).NotTo(HaveOccurred())
		app := (&cli.OpenApiCli{Api: api, AppName: "okapi"}).New()
		client := &queryClient{}
		const filter = `{"label": "tea & coffee + ice", "unit": "ml"}`
		err = app.Run(&mockCliContext{client: client}, []string{"okapi", "x", "get", "--filter", filter})
		Expect(err).NotTo(HaveOccurred())
		u, err := url.Parse(client.uri)
		Expect(err).NotTo(HaveOccurred())
		Expect(u.Query()["filter"]).To(Equal([]string{filter}))
		Expect(api.Endpoints()["x_get"].Params["filter"].Type).To(Equal(paramType))
	},
		Entry("content", "content: {application/json: {schema: {type: object}}}", "string"),
		Entry("object", "schema: {type: object, additionalProperties: {type: string}}", "object"),
		Entry("no type", "schema: {}", ""),
	)
})
