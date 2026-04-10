package capella_mcp

import (
	capella "capella-mcp/httpClient"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func RegisterTools(server *mcp.Server, client *capella.Client) {
	registerListClusters(server, client)
	registerCreateCluster(server, client)
	registerListBuckets(server, client)
	registerCreateBucket(server, client)
	registerListCollections(server, client)
	registerCreateCollection(server, client)
}
