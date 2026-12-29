package val

import (
	"net/url"

	log "github.com/sirupsen/logrus"

	"github.com/KnutZuidema/golio/internal"
)

// ContentClient provides methods for the content endpoints of the VALORANT API.
type ContentClient struct {
	c *internal.Client
}

// GetContent returns information about the in-game contents e.g. skins, maps, etc.
func (cc *ContentClient) GetContent(locale Locale) (*ContentInfo, error) {
	logger := cc.logger().WithField("method", "GetContent")
	endpoint := endPointGetContent
	if locale != "" {
		endpoint = endPointGetContent + "?locale=" + url.QueryEscape(string(locale))
	}
	var contents *ContentInfo
	if err := cc.c.GetInto(endpoint, &contents); err != nil {
		logger.Debug(err)
		return nil, err
	}
	return contents, nil
}

func (cc *ContentClient) logger() log.FieldLogger {
	return cc.c.Logger().WithField("category", "content")
}
