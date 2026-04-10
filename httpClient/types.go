package httpClient

type CreateClusterRequest struct {
	Name            string           `json:"name"`
	Description     string           `json:"description,omitempty"`
	CloudProvider   *CloudProvider   `json:"cloudProvider"`
	CouchbaseServer *CouchbaseServer `json:"couchbaseServer,omitempty"`
	ServiceGroups   []ServiceGroup   `json:"serviceGroups"`
	Availability    *Availability    `json:"availability"`
	Support         *Support         `json:"support"`
}

type CloudProvider struct {
	Type   string `json:"type"`
	Region string `json:"region"`
	CIDR   string `json:"cidr,omitempty"`
}

type CouchbaseServer struct {
	Version string `json:"version,omitempty"`
}

type ServiceGroup struct {
	Node       *Node    `json:"node"`
	NumOfNodes int      `json:"numOfNodes"`
	Services   []string `json:"services"`
}

type Node struct {
	Compute *Compute `json:"compute"`
	Disk    *Disk    `json:"disk"`
}

type Compute struct {
	CPU int `json:"cpu"`
	RAM int `json:"ram"`
}

type Disk struct {
	Type    string `json:"type,omitempty"`
	Storage int    `json:"storage"`
	IOPS    int    `json:"iops,omitempty"`
}

type Availability struct {
	Type string `json:"type"`
}

type Support struct {
	Plan     string `json:"plan"`
	Timezone string `json:"timezone,omitempty"`
}

type Cluster struct {
	ID              string           `json:"id"`
	Name            string           `json:"name"`
	Description     string           `json:"description"`
	CloudProvider   *CloudProvider   `json:"cloudProvider"`
	CouchbaseServer *CouchbaseServer `json:"couchbaseServer"`
	CurrentState    string           `json:"currentState"`
	Availability    *Availability    `json:"availability"`
	Support         *Support         `json:"support"`
}

type ListClustersResponse struct {
	Data []Cluster `json:"data"`
}

// --- Bucket types ---

type CreateBucketRequest struct {
	Name                     string `json:"name"`
	Type                     string `json:"type,omitempty"`
	StorageBackend           string `json:"storageBackend,omitempty"`
	MemoryAllocationInMB     int    `json:"memoryAllocationInMb"`
	BucketConflictResolution string `json:"bucketConflictResolution,omitempty"`
	DurabilityLevel          string `json:"durabilityLevel,omitempty"`
	Replicas                 int    `json:"replicas,omitempty"`
	Flush                    bool   `json:"flush,omitempty"`
	TimeToLiveInSeconds      int    `json:"timeToLiveInSeconds,omitempty"`
	EvictionPolicy           string `json:"evictionPolicy,omitempty"`
}

type Bucket struct {
	ID                       string `json:"id"`
	Name                     string `json:"name"`
	Type                     string `json:"type"`
	StorageBackend           string `json:"storageBackend"`
	MemoryAllocationInMB     int    `json:"memoryAllocationInMb"`
	BucketConflictResolution string `json:"bucketConflictResolution"`
	DurabilityLevel          string `json:"durabilityLevel"`
	Replicas                 int    `json:"replicas"`
	Flush                    bool   `json:"flush"`
	TimeToLiveInSeconds      int    `json:"timeToLiveInSeconds"`
	EvictionPolicy           string `json:"evictionPolicy"`
}

type ListBucketsResponse struct {
	Data []Bucket `json:"data"`
}

// --- Collection types ---

type CreateCollectionRequest struct {
	Name   string `json:"name"`
	MaxTTL int    `json:"maxTTL,omitempty"`
}

type Collection struct {
	Name   string `json:"name"`
	MaxTTL int    `json:"maxTTL"`
}

type Scope struct {
	Name        string       `json:"name"`
	Collections []Collection `json:"collections"`
}

type ListScopesResponse struct {
	Scopes []Scope `json:"scopes"`
}
