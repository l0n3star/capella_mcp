package httpClient

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func (c *Client) CreateCluster(projectID string, req *CreateClusterRequest) ([]byte, error) {
	path := fmt.Sprintf("/v4/organizations/%s/projects/%s/clusters", c.orgID, projectID)
	return c.do(http.MethodPost, path, req)
}

func (c *Client) ListClusters(projectID string) (*ListClustersResponse, error) {
	path := fmt.Sprintf("/v4/organizations/%s/projects/%s/clusters", c.orgID, projectID)
	data, err := c.do(http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	var resp ListClustersResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}
	return &resp, nil
}

func (c *Client) CreateBucket(projectID, clusterID string, req *CreateBucketRequest) ([]byte, error) {
	path := fmt.Sprintf("/v4/organizations/%s/projects/%s/clusters/%s/buckets", c.orgID, projectID, clusterID)
	return c.do(http.MethodPost, path, req)
}

func (c *Client) ListBuckets(projectID, clusterID string) (*ListBucketsResponse, error) {
	path := fmt.Sprintf("/v4/organizations/%s/projects/%s/clusters/%s/buckets", c.orgID, projectID, clusterID)
	data, err := c.do(http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	var resp ListBucketsResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}
	return &resp, nil
}

func (c *Client) CreateCollection(projectID, clusterID, bucketID, scopeName string, req *CreateCollectionRequest) ([]byte, error) {
	path := fmt.Sprintf("/v4/organizations/%s/projects/%s/clusters/%s/buckets/%s/scopes/%s/collections",
		c.orgID, projectID, clusterID, bucketID, scopeName)
	return c.do(http.MethodPost, path, req)
}

func (c *Client) ListCollections(projectID, clusterID, bucketID, scopeName string) ([]Collection, error) {
	path := fmt.Sprintf("/v4/organizations/%s/projects/%s/clusters/%s/buckets/%s/scopes/%s/collections",
		c.orgID, projectID, clusterID, bucketID, scopeName)
	data, err := c.do(http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Data []Collection `json:"data"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}
	return resp.Data, nil
}
