# Changelog

Each release of this provider is built from one Uru release.

## 0.6.0

Built from the Uru 0.6 release line.

Supports: Uru 0.6.x.

### API changes since 0.6.0-rc.3

#### GET /backups
- added the optional property `data/items/prefix` to the response with the `200` status
- added the optional property `data/items/storage_endpoint_id` to the response with the `200` status

#### GET /backups/{bid}
- added the optional property `data/prefix` to the response with the `200` status
- added the optional property `data/storage_endpoint_id` to the response with the `200` status

#### POST /clusters/{id}/san/luns/{wwid}/wipe
- endpoint added

#### GET /datastores
- added the optional property `data/items/cluster_ids` to the response with the `200` status
- added the optional property `data/items/other_cluster_count` to the response with the `200` status

#### POST /datastores
- added the new optional request property `cluster_ids`
- added the optional property `data/cluster_ids` to the response with the `200` status
- added the optional property `data/other_cluster_count` to the response with the `200` status

#### GET /datastores/{id}
- added the optional property `data/cluster_ids` to the response with the `200` status
- added the optional property `data/other_cluster_count` to the response with the `200` status

#### PATCH /datastores/{id}
- added the new optional request property `cluster_ids`
- added the non-success response with the status `409`
- added the optional property `data/cluster_ids` to the response with the `200` status
- added the optional property `data/other_cluster_count` to the response with the `200` status

#### PATCH /datastores/{id}/folder
- added the optional property `data/cluster_ids` to the response with the `200` status
- added the optional property `data/other_cluster_count` to the response with the `200` status

#### PATCH /datastores/{id}/name
- added the optional property `data/cluster_ids` to the response with the `200` status
- added the optional property `data/other_cluster_count` to the response with the `200` status

#### GET /networks
- added the optional property `data/items/cluster_ids` to the response with the `200` status
- added the optional property `data/items/cluster_uplinks` to the response with the `200` status
- added the optional property `data/items/other_cluster_count` to the response with the `200` status

#### POST /networks
- added the new optional request property `cluster_ids`
- added the new optional request property `cluster_uplinks`
- added the optional property `data/cluster_ids` to the response with the `200` status
- added the optional property `data/cluster_uplinks` to the response with the `200` status
- added the optional property `data/other_cluster_count` to the response with the `200` status

#### GET /networks/{id}
- added the optional property `data/cluster_ids` to the response with the `200` status
- added the optional property `data/cluster_uplinks` to the response with the `200` status
- added the optional property `data/other_cluster_count` to the response with the `200` status

#### PATCH /networks/{id}
- added the new optional request property `cluster_ids`
- added the new optional request property `cluster_uplinks`
- added the optional property `data/cluster_ids` to the response with the `200` status
- added the optional property `data/cluster_uplinks` to the response with the `200` status
- added the optional property `data/other_cluster_count` to the response with the `200` status

#### POST /reserved-ips
- added the new optional request property `cluster_id`

#### GET /storage-endpoints
- added the optional property `data/items/backups` to the response with the `200` status

#### POST /storage-endpoints
- added the optional property `data/backups` to the response with the `200` status

#### GET /storage-endpoints/names
- endpoint added

#### DELETE /storage-endpoints/{id}
- added the non-success response with the status `409`

#### GET /storage-endpoints/{id}
- added the optional property `data/backups` to the response with the `200` status

#### PUT /storage-endpoints/{id}
- added the optional property `data/backups` to the response with the `200` status

#### POST /storage-endpoints/{id}/test-location
- endpoint added

#### GET /vms/{id}/backups
- added the optional property `data/items/prefix` to the response with the `200` status
- added the optional property `data/items/storage_endpoint_id` to the response with the `200` status

#### POST /vms/{id}/backups
- added the new optional request property `prefix`
- added the new optional request property `storage_endpoint_id`
- the request property `datastore_id` became optional

## 0.6.0-rc.4

Built from the Uru 0.6 release line.

Supports: Uru 0.6.x.

### API changes since 0.6.0-rc.3

No API changes.

## 0.6.0-rc.3

Built from the Uru 0.6 release line.

Supports: Uru 0.6.x.

### API changes

First release of this provider.
