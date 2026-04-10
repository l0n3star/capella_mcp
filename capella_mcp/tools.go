package capella_mcp

import (
	"context"
	"fmt"

	capella "capella-mcp/httpClient"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func registerListClusters(server *mcp.Server, client *capella.Client) {
	type ListClustersArgs struct {
		ProjectID string `json:"projectId" jsonschema:"required,the project ID to list clusters for"`
	}
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_clusters",
		Description: "List all Couchbase Capella clusters in a project.",
		Annotations: &mcp.ToolAnnotations{
			ReadOnlyHint: true,
			Title:        "List Clusters",
		},
	}, func(ctx context.Context, req *mcp.CallToolRequest, args ListClustersArgs) (*mcp.CallToolResult, any, error) {
		resp, err := client.ListClusters(args.ProjectID)
		if err != nil {
			return errorResult(fmt.Sprintf("Failed to list clusters: %v", err)), nil, nil
		}
		return jsonResult(resp)
	})
}

func registerCreateCluster(server *mcp.Server, client *capella.Client) {
	type CreateClusterArgs struct {
		ProjectID     string `json:"projectId" jsonschema:"required,the project ID to create the cluster in"`
		Name          string `json:"name" jsonschema:"required,name of the cluster"`
		Description   string `json:"description,omitempty" jsonschema:"optional description of the cluster"`
		CloudProvider string `json:"cloudProvider" jsonschema:"required,cloud provider: aws gcp or azure"`
		Region        string `json:"region" jsonschema:"required,cloud provider region e.g. us-east-1"`
		CIDR          string `json:"cidr,omitempty" jsonschema:"CIDR block for the cluster network"`
		// Node configuration
		CPU        int    `json:"cpu" jsonschema:"required,number of vCPUs e.g. 4 8 16 32 64"`
		RAM        int    `json:"ram" jsonschema:"required,RAM in GB e.g. 16 32 64"`
		DiskType   string `json:"diskType,omitempty" jsonschema:"disk type e.g. gp3 io2 pd-ssd"`
		DiskSizeGb int    `json:"diskSizeGb" jsonschema:"required,disk storage in GB"`
		DiskIOPS   int    `json:"diskIops,omitempty" jsonschema:"disk IOPS"`
		NumNodes   int    `json:"numNodes" jsonschema:"required,number of nodes (minimum 3 for multi availability)"`
		// Services
		Services []string `json:"services" jsonschema:"required,list of services: data index query search analytics eventing"`
		// Availability and support
		AvailabilityType string `json:"availabilityType" jsonschema:"required,single or multi"`
		SupportPlan      string `json:"supportPlan" jsonschema:"required,support plan: basic developer pro enterprise"`
		SupportTimezone  string `json:"supportTimezone,omitempty" jsonschema:"support timezone e.g. PT ET GMT IST"`
		// Couchbase server version
		ServerVersion string `json:"serverVersion,omitempty" jsonschema:"Couchbase Server version e.g. 7.2"`
	}
	mcp.AddTool(server, &mcp.Tool{
		Name:        "create_cluster",
		Description: "Create a new Couchbase Capella cluster in a project. Requires specifying the cloud provider, region, node configuration, services, and support plan.",
		Annotations: &mcp.ToolAnnotations{
			DestructiveHint: new(false),
			IdempotentHint:  false,
			OpenWorldHint:   new(true),
			Title:           "Create Cluster",
		},
	}, func(ctx context.Context, req *mcp.CallToolRequest, args CreateClusterArgs) (*mcp.CallToolResult, any, error) {
		createReq := &capella.CreateClusterRequest{
			Name:        args.Name,
			Description: args.Description,
			CloudProvider: &capella.CloudProvider{
				Type:   args.CloudProvider,
				Region: args.Region,
				CIDR:   args.CIDR,
			},
			ServiceGroups: []capella.ServiceGroup{
				{
					Node: &capella.Node{
						Compute: &capella.Compute{
							CPU: args.CPU,
							RAM: args.RAM,
						},
						Disk: &capella.Disk{
							Type:    args.DiskType,
							Storage: args.DiskSizeGb,
							IOPS:    args.DiskIOPS,
						},
					},
					NumOfNodes: args.NumNodes,
					Services:   args.Services,
				},
			},
			Availability: &capella.Availability{Type: args.AvailabilityType},
			Support: &capella.Support{
				Plan:     args.SupportPlan,
				Timezone: args.SupportTimezone,
			},
		}
		if args.ServerVersion != "" {
			createReq.CouchbaseServer = &capella.CouchbaseServer{Version: args.ServerVersion}
		}

		data, err := client.CreateCluster(args.ProjectID, createReq)
		if err != nil {
			return errorResult(fmt.Sprintf("Failed to create cluster: %v", err)), nil, nil
		}
		return textResult(fmt.Sprintf("Cluster creation initiated. Response: %s", string(data)))
	})
}

func registerListBuckets(server *mcp.Server, client *capella.Client) {
	type ListBucketsArgs struct {
		ProjectID string `json:"projectId" jsonschema:"required,the project ID"`
		ClusterID string `json:"clusterId" jsonschema:"required,the cluster ID to list buckets for"`
	}
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_buckets",
		Description: "List all buckets in a Couchbase Capella cluster.",
		Annotations: &mcp.ToolAnnotations{
			ReadOnlyHint: true,
			Title:        "List Buckets",
		},
	}, func(ctx context.Context, req *mcp.CallToolRequest, args ListBucketsArgs) (*mcp.CallToolResult, any, error) {
		resp, err := client.ListBuckets(args.ProjectID, args.ClusterID)
		if err != nil {
			return errorResult(fmt.Sprintf("Failed to list buckets: %v", err)), nil, nil
		}
		return jsonResult(resp)
	})
}

func registerCreateBucket(server *mcp.Server, client *capella.Client) {
	type CreateBucketArgs struct {
		ProjectID                string `json:"projectId" jsonschema:"required,the project ID"`
		ClusterID                string `json:"clusterId" jsonschema:"required,the cluster ID to create the bucket in"`
		Name                     string `json:"name" jsonschema:"required,name of the bucket"`
		Type                     string `json:"type,omitempty" jsonschema:"bucket type: couchbase ephemeral or memcached. Defaults to couchbase"`
		StorageBackend           string `json:"storageBackend,omitempty" jsonschema:"storage backend: couchstore or magma. Defaults to couchstore"`
		MemoryAllocationInMB     int    `json:"memoryAllocationInMb" jsonschema:"required,memory allocation in MB for the bucket"`
		BucketConflictResolution string `json:"bucketConflictResolution,omitempty" jsonschema:"conflict resolution: seqno or lww. Defaults to seqno"`
		DurabilityLevel          string `json:"durabilityLevel,omitempty" jsonschema:"durability level: none majority majorityAndPersistActive persistToMajority"`
		Replicas                 int    `json:"replicas,omitempty" jsonschema:"number of replicas (0 1 2 or 3)"`
		Flush                    bool   `json:"flush,omitempty" jsonschema:"whether flush is enabled"`
		TimeToLiveInSeconds      int    `json:"timeToLiveInSeconds,omitempty" jsonschema:"default TTL for documents in seconds. 0 means no expiry"`
		EvictionPolicy           string `json:"evictionPolicy,omitempty" jsonschema:"eviction policy: fullEviction valueOnly noEviction nruEviction"`
	}
	mcp.AddTool(server, &mcp.Tool{
		Name:        "create_bucket",
		Description: "Create a new bucket in a Couchbase Capella cluster.",
		Annotations: &mcp.ToolAnnotations{
			DestructiveHint: new(false),
			IdempotentHint:  false,
			OpenWorldHint:   new(true),
			Title:           "Create Bucket",
		},
	}, func(ctx context.Context, req *mcp.CallToolRequest, args CreateBucketArgs) (*mcp.CallToolResult, any, error) {
		createReq := &capella.CreateBucketRequest{
			Name:                     args.Name,
			Type:                     args.Type,
			StorageBackend:           args.StorageBackend,
			MemoryAllocationInMB:     args.MemoryAllocationInMB,
			BucketConflictResolution: args.BucketConflictResolution,
			DurabilityLevel:          args.DurabilityLevel,
			Replicas:                 args.Replicas,
			Flush:                    args.Flush,
			TimeToLiveInSeconds:      args.TimeToLiveInSeconds,
			EvictionPolicy:           args.EvictionPolicy,
		}

		data, err := client.CreateBucket(args.ProjectID, args.ClusterID, createReq)
		if err != nil {
			return errorResult(fmt.Sprintf("Failed to create bucket: %v", err)), nil, nil
		}
		return textResult(fmt.Sprintf("Bucket created successfully. Response: %s", string(data)))
	})
}

func registerListCollections(server *mcp.Server, client *capella.Client) {
	type ListCollectionsArgs struct {
		ProjectID string `json:"projectId" jsonschema:"required,the project ID"`
		ClusterID string `json:"clusterId" jsonschema:"required,the cluster ID"`
		BucketID  string `json:"bucketId" jsonschema:"required,the bucket ID"`
		ScopeName string `json:"scopeName" jsonschema:"required,the scope name to list collections for"`
	}
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_collections",
		Description: "List all collections in a scope within a Couchbase Capella bucket.",
		Annotations: &mcp.ToolAnnotations{
			ReadOnlyHint: true,
			Title:        "List Collections",
		},
	}, func(ctx context.Context, req *mcp.CallToolRequest, args ListCollectionsArgs) (*mcp.CallToolResult, any, error) {
		collections, err := client.ListCollections(args.ProjectID, args.ClusterID, args.BucketID, args.ScopeName)
		if err != nil {
			return errorResult(fmt.Sprintf("Failed to list collections: %v", err)), nil, nil
		}
		return jsonResult(collections)
	})
}

func registerCreateCollection(server *mcp.Server, client *capella.Client) {
	type CreateCollectionArgs struct {
		ProjectID string `json:"projectId" jsonschema:"required,the project ID"`
		ClusterID string `json:"clusterId" jsonschema:"required,the cluster ID"`
		BucketID  string `json:"bucketId" jsonschema:"required,the bucket ID"`
		ScopeName string `json:"scopeName" jsonschema:"required,the scope name to create the collection in"`
		Name      string `json:"name" jsonschema:"required,name of the collection"`
		MaxTTL    int    `json:"maxTTL,omitempty" jsonschema:"maximum TTL for documents in seconds. 0 means no expiry"`
	}
	mcp.AddTool(server, &mcp.Tool{
		Name:        "create_collection",
		Description: "Create a new collection in a scope within a Couchbase Capella bucket.",
		Annotations: &mcp.ToolAnnotations{
			DestructiveHint: new(false),
			IdempotentHint:  false,
			OpenWorldHint:   new(true),
			Title:           "Create Collection",
		},
	}, func(ctx context.Context, req *mcp.CallToolRequest, args CreateCollectionArgs) (*mcp.CallToolResult, any, error) {
		createReq := &capella.CreateCollectionRequest{
			Name:   args.Name,
			MaxTTL: args.MaxTTL,
		}

		data, err := client.CreateCollection(args.ProjectID, args.ClusterID, args.BucketID, args.ScopeName, createReq)
		if err != nil {
			return errorResult(fmt.Sprintf("Failed to create collection: %v", err)), nil, nil
		}
		return textResult(fmt.Sprintf("Collection created successfully. Response: %s", string(data)))
	})
}
