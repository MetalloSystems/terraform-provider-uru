# Changelog

Each release of this provider is built from one Uru release.

## 0.7.0-rc.2

Built from the Uru 0.7 release line.

Supports: Uru 0.7.x.

### Deprecations

- `DELETE /datastores/{id}/files`: endpoint deprecated
- `GET /datastores/{id}/files`: endpoint deprecated
- `POST /datastores/{id}/files/import`: endpoint deprecated
- `POST /datastores/{id}/files/uploads`: endpoint deprecated
- `DELETE /datastores/{id}/files/uploads/{upload_id}`: endpoint deprecated
- `GET /datastores/{id}/files/uploads/{upload_id}`: endpoint deprecated
- `PUT /datastores/{id}/files/uploads/{upload_id}`: endpoint deprecated
- `POST /datastores/{id}/files/uploads/{upload_id}/complete`: endpoint deprecated
- `POST /images`: request property `path` deprecated
- `POST /images`: request property `remove_source` deprecated

### API changes since 0.7.0-rc.1

#### DELETE /datastores/{id}/files
- endpoint deprecated
- removed the non-success response with the status `400`
- removed the non-success response with the status `403`
- removed the non-success response with the status `404`
- removed the non-success response with the status `409`
- removed the non-success response with the status `500`

#### GET /datastores/{id}/files
- endpoint deprecated
- removed the non-success response with the status `400`
- removed the non-success response with the status `403`
- removed the non-success response with the status `404`
- removed the non-success response with the status `409`
- removed the non-success response with the status `500`

#### POST /datastores/{id}/files/import
- endpoint deprecated
- the request property `path` became optional
- the request property `url` became optional
- the `path` request property's maxLength was unset from `1024`
- the `url` request property's maxLength was unset from `4096`
- removed the non-success response with the status `400`
- removed the non-success response with the status `403`
- removed the non-success response with the status `404`
- removed the non-success response with the status `409`
- removed the non-success response with the status `413`
- removed the non-success response with the status `500`

#### POST /datastores/{id}/files/uploads
- endpoint deprecated
- the request property `path` became optional
- the `path` request property's maxLength was unset from `1024`
- the `size` request property's min was unset from `0.00`
- removed the non-success response with the status `400`
- removed the non-success response with the status `403`
- removed the non-success response with the status `404`
- removed the non-success response with the status `409`
- removed the non-success response with the status `413`
- removed the non-success response with the status `500`

#### DELETE /datastores/{id}/files/uploads/{upload_id}
- endpoint deprecated
- removed the non-success response with the status `400`
- removed the non-success response with the status `403`
- removed the non-success response with the status `404`
- removed the non-success response with the status `409`
- removed the non-success response with the status `500`

#### GET /datastores/{id}/files/uploads/{upload_id}
- endpoint deprecated
- removed the non-success response with the status `400`
- removed the non-success response with the status `403`
- removed the non-success response with the status `404`
- removed the non-success response with the status `409`
- removed the non-success response with the status `500`

#### PUT /datastores/{id}/files/uploads/{upload_id}
- endpoint deprecated
- removed the non-success response with the status `400`
- removed the non-success response with the status `403`
- removed the non-success response with the status `404`
- removed the non-success response with the status `409`
- removed the non-success response with the status `500`
- removed the non-success response with the status `502`

#### POST /datastores/{id}/files/uploads/{upload_id}/complete
- endpoint deprecated
- removed the non-success response with the status `400`
- removed the non-success response with the status `403`
- removed the non-success response with the status `404`
- removed the non-success response with the status `409`
- removed the non-success response with the status `500`

#### GET /datastores/{id}/stats
- added the non-success response with the status `503`

#### GET /datastores/{id}/volumes
- added the non-success response with the status `503`

#### DELETE /datastores/{id}/volumes/{disk_id}
- added the non-success response with the status `503`

#### POST /images
- request property `path` deprecated
- request property `remove_source` deprecated
- the `path` request property's maxLength was unset from `1024`

#### GET /load-balancers
- endpoint added

#### POST /load-balancers
- endpoint added

#### DELETE /load-balancers/{id}
- endpoint added

#### GET /load-balancers/{id}
- endpoint added

#### PATCH /load-balancers/{id}
- endpoint added

#### POST /load-balancers/{id}/listeners
- endpoint added

#### DELETE /load-balancers/{id}/listeners/{listenerId}
- endpoint added

#### POST /load-balancers/{id}/members
- endpoint added

#### DELETE /load-balancers/{id}/members/{portId}
- endpoint added

#### GET /routers/{id}/usage
- added the optional property `data/clusters/items/load_balancers` to the response with the `200` status

#### POST /vms
- :warning: removed the enum value `block` of the request property `disks/items/type`
- :warning: removed the enum value `file` of the request property `disks/items/type`
- added the non-success response with the status `503`

#### PATCH /vms/{id}
- :warning: removed the enum value `block` of the request property `disks/items/type`
- :warning: removed the enum value `file` of the request property `disks/items/type`
- added the non-success response with the status `503`

#### GET /vms/{id}/cloud-init
- added the optional property `data/user_data_hidden` to the response with the `200` status

#### PUT /vms/{id}/cloud-init
- added the optional property `data/user_data_hidden` to the response with the `200` status

#### GET /vms/{id}/windows-setup
- added the optional property `data/script_hidden` to the response with the `200` status

#### PUT /vms/{id}/windows-setup
- added the optional property `data/script_hidden` to the response with the `200` status

## 0.7.0-rc.1

Built from the Uru 0.7 release line.

Supports: Uru 0.7.x.

### Deprecations

- `GET /datastores`: response property `data/items/other_cluster_count` deprecated
- `POST /datastores`: response property `data/other_cluster_count` deprecated
- `GET /datastores/{id}`: response property `data/other_cluster_count` deprecated
- `PATCH /datastores/{id}`: response property `data/other_cluster_count` deprecated
- `PATCH /datastores/{id}/folder`: response property `data/other_cluster_count` deprecated
- `PATCH /datastores/{id}/name`: response property `data/other_cluster_count` deprecated
- `GET /networks`: response property `data/items/other_cluster_count` deprecated
- `POST /networks`: response property `data/other_cluster_count` deprecated
- `GET /networks/{id}`: response property `data/other_cluster_count` deprecated
- `PATCH /networks/{id}`: response property `data/other_cluster_count` deprecated
- `POST /users`: request property `password` deprecated
- `PUT /users/{id}/password`: endpoint deprecated
- `PUT /users/{id}/password`: request property `password` deprecated

### API changes since 0.6.0

#### GET /access-allowlist
- endpoint added

#### PUT /access-allowlist
- endpoint added

#### POST /agent/chat
- :warning: api path removed without deprecation

#### GET /ai-clients
- endpoint added

#### DELETE /ai-clients/{id}
- endpoint added

#### PUT /ai-clients/{id}
- endpoint added

#### POST /ai-clients/{id}/pause
- endpoint added

#### POST /ai-clients/{id}/resume
- endpoint added

#### GET /audit
- added the new optional `query` request parameter `cluster_id`
- added the non-success response with the status `400`
- added the optional property `data/entries/items/actor_token_id` to the response with the `200` status
- added the optional property `data/entries/items/cluster_id` to the response with the `200` status

#### GET /backups
- :warning: api path removed without deprecation

#### DELETE /backups/{bid}
- :warning: api path removed without deprecation

#### GET /backups/{bid}
- :warning: api path removed without deprecation

#### GET /backups/{bid}/interfaces
- :warning: api path removed without deprecation

#### POST /backups/{bid}/restore
- :warning: api path removed without deprecation

#### GET /clusters
- removed the non-success response with the status `403`
- added the optional property `data/items/access` to the response with the `200` status

#### POST /clusters
- added the non-success response with the status `413`
- added the optional property `data/access` to the response with the `200` status

#### GET /clusters/summary
- endpoint added

#### GET /clusters/{id}
- added the optional property `data/access` to the response with the `200` status

#### PATCH /clusters/{id}
- added the non-success response with the status `413`
- added the optional property `data/access` to the response with the `200` status

#### GET /clusters/{id}/balancer
- added the optional property `data/other_nodes` to the response with the `200` status

#### POST /clusters/{id}/balancer/run
- added the optional property `data/other_nodes` to the response with the `200` status

#### GET /clusters/{id}/cpu-baselines
- endpoint added

#### GET /clusters/{id}/ha
- added the optional property `data/other_nodes` to the response with the `200` status

#### POST /clusters/{id}/iscsi/rescan
- endpoint added

#### GET /clusters/{id}/iscsi/targets
- added the optional property `data/items/nodes/items/errors` to the response with the `200` status
- added the optional property `data/items/other_nodes` to the response with the `200` status

#### POST /clusters/{id}/iscsi/targets
- added the non-success response with the status `413`
- added the optional property `data/nodes/items/errors` to the response with the `200` status
- added the optional property `data/other_nodes` to the response with the `200` status

#### GET /clusters/{id}/metrics
- added the optional property `data/other_nodes` to the response with the `200` status

#### GET /clusters/{id}/nodes/metrics/summary
- added the optional property `data/other_nodes` to the response with the `200` status

#### PUT /clusters/{id}/overlay-transport
- added the non-success response with the status `413`
- added the optional property `data/other_nodes` to the response with the `200` status

#### GET /clusters/{id}/overlay-transport/nodes
- added the optional property `other_nodes` to the response with the `200` status

#### GET /clusters/{id}/san/luns
- added the optional property `data/items/other_nodes` to the response with the `200` status

#### POST /clusters/{id}/san/luns/{wwid}/wipe
- added the non-success response with the status `413`
- added the optional property `data/disk_id` to the response with the `202` status

#### GET /clusters/{id}/settings
- added the optional property `data/cpu_baseline` to the response with the `200` status

#### PUT /clusters/{id}/settings
- added the new optional request property `oneOf[#/components/schemas/UpdateClusterSettingsRequest]/cpu_baseline`
- added the non-success response with the status `409`
- added the non-success response with the status `413`
- added the optional property `data/cpu_baseline` to the response with the `200` status

#### PUT /clusters/{id}/storage-network
- added the non-success response with the status `413`
- added the optional property `data/other_nodes` to the response with the `200` status

#### GET /clusters/{id}/storage-network/nodes
- added the optional property `other_nodes` to the response with the `200` status

#### GET /clusters/{id}/update
- endpoint added

#### POST /clusters/{id}/update
- endpoint added

#### POST /clusters/{id}/update/cancel
- endpoint added

#### GET /clusters/{id}/update/check
- endpoint added

#### POST /clusters/{id}/update/resume
- endpoint added

#### POST /clusters/{id}/update/skip
- endpoint added

#### GET /clusters/{id}/vms/usage
- added the new enum value `at_cpu_limit` to the `query` request parameter `include`
- added the optional property `data/at_cpu_limit_vms` to the response with the `200` status
- added the optional property `data/thresholds/at_cpu_limit_ratio` to the response with the `200` status
- added the optional property `data/vms/items/at_cpu_limit` to the response with the `200` status
- added the optional property `data/vms/items/cpu_limit_mhz` to the response with the `200` status
- added the optional property `data/vms/items/cpu_limit_ratio` to the response with the `200` status

#### GET /datastores
- :warning: added the new `datastore.volume.create` enum value to the `data/items/task/type` response property for the response status `200`
- :warning: added the new `datastore.volume.fill` enum value to the `data/items/task/type` response property for the response status `200`
- added the new optional `query` request parameter `cluster_id`
- added the non-success response with the status `400`
- added the optional property `data/items/inaccessible` to the response with the `200` status
- added the optional property `data/items/other_clusters` to the response with the `200` status
- added the optional property `data/items/other_nodes` to the response with the `200` status
- response property `data/items/other_cluster_count` deprecated

#### POST /datastores
- :warning: added the new `datastore.volume.create` enum value to the `data/task/type` response property for the response status `200`
- :warning: added the new `datastore.volume.fill` enum value to the `data/task/type` response property for the response status `200`
- added the non-success response with the status `413`
- added the optional property `data/disk_id` to the response with the `202` status
- added the optional property `data/inaccessible` to the response with the `200` status
- added the optional property `data/other_clusters` to the response with the `200` status
- added the optional property `data/other_nodes` to the response with the `200` status
- response property `data/other_cluster_count` deprecated

#### DELETE /datastores/{id}
- added the optional property `data/disk_id` to the response with the `202` status

#### GET /datastores/{id}
- :warning: added the new `datastore.volume.create` enum value to the `data/task/type` response property for the response status `200`
- :warning: added the new `datastore.volume.fill` enum value to the `data/task/type` response property for the response status `200`
- added the optional property `data/inaccessible` to the response with the `200` status
- added the optional property `data/other_clusters` to the response with the `200` status
- added the optional property `data/other_nodes` to the response with the `200` status
- response property `data/other_cluster_count` deprecated

#### PATCH /datastores/{id}
- :warning: added the new `datastore.volume.create` enum value to the `data/task/type` response property for the response status `200`
- :warning: added the new `datastore.volume.fill` enum value to the `data/task/type` response property for the response status `200`
- added the non-success response with the status `413`
- added the optional property `data/inaccessible` to the response with the `200` status
- added the optional property `data/other_clusters` to the response with the `200` status
- added the optional property `data/other_nodes` to the response with the `200` status
- response property `data/other_cluster_count` deprecated

#### POST /datastores/{id}/disks
- added the non-success response with the status `413`
- added the optional property `data/disk_id` to the response with the `202` status

#### POST /datastores/{id}/disks/replace
- added the non-success response with the status `413`
- added the optional property `data/disk_id` to the response with the `202` status

#### POST /datastores/{id}/files/import
- added the non-success response with the status `413`

#### POST /datastores/{id}/files/uploads
- added the non-success response with the status `413`

#### PATCH /datastores/{id}/folder
- :warning: added the new `datastore.volume.create` enum value to the `data/task/type` response property for the response status `200`
- :warning: added the new `datastore.volume.fill` enum value to the `data/task/type` response property for the response status `200`
- added the non-success response with the status `413`
- added the optional property `data/inaccessible` to the response with the `200` status
- added the optional property `data/other_clusters` to the response with the `200` status
- added the optional property `data/other_nodes` to the response with the `200` status
- response property `data/other_cluster_count` deprecated

#### GET /datastores/{id}/folder-preview
- endpoint added

#### POST /datastores/{id}/grow
- added the optional property `data/disk_id` to the response with the `202` status

#### POST /datastores/{id}/image-uploads
- endpoint added

#### DELETE /datastores/{id}/image-uploads/{upload_id}
- endpoint added

#### GET /datastores/{id}/image-uploads/{upload_id}
- endpoint added

#### PUT /datastores/{id}/image-uploads/{upload_id}
- endpoint added

#### POST /datastores/{id}/image-uploads/{upload_id}/complete
- endpoint added

#### GET /datastores/{id}/metrics
- added the optional property `data/other_nodes` to the response with the `200` status

#### PATCH /datastores/{id}/name
- :warning: added the new `datastore.volume.create` enum value to the `data/task/type` response property for the response status `200`
- :warning: added the new `datastore.volume.fill` enum value to the `data/task/type` response property for the response status `200`
- added the non-success response with the status `413`
- added the optional property `data/inaccessible` to the response with the `200` status
- added the optional property `data/other_clusters` to the response with the `200` status
- added the optional property `data/other_nodes` to the response with the `200` status
- response property `data/other_cluster_count` deprecated

#### GET /datastores/{id}/usage
- endpoint added

#### GET /datastores/{id}/volumes
- added the optional property `data/items/node_id` to the response with the `200` status
- added the optional property `data/items/other_former_vm` to the response with the `200` status
- added the optional property `data/items/other_vm` to the response with the `200` status
- added the optional property `data/items/plugin` to the response with the `200` status

#### POST /datastores/{id}/volumes
- endpoint added

#### DELETE /datastores/{id}/volumes/{disk_id}
- added the optional property `data/disk_id` to the response with the `202` status

#### POST /datastores/{id}/volumes/{disk_id}/flatten
- added the optional property `data/disk_id` to the response with the `202` status

#### GET /folders
- :warning: added the new `image` enum value to the `data/items/resource_type` response property for the response status `200`
- :warning: added the new `network` enum value to the `data/items/resource_type` response property for the response status `200`
- :warning: deleted the `query` request parameter `cluster_id`
- added the optional property `data/items/access` to the response with the `200` status
- removed the optional property `data/items/cluster_id` from the response with the `200` status

#### POST /folders
- :warning: added the new `image` enum value to the `data/resource_type` response property for the response status `200`
- :warning: added the new `network` enum value to the `data/resource_type` response property for the response status `200`
- :warning: removed the request property `cluster_id`
- added the new `image` enum value to the request property `resource_type`
- added the new `network` enum value to the request property `resource_type`
- added the non-success response with the status `413`
- added the optional property `data/access` to the response with the `200` status
- removed the optional property `data/cluster_id` from the response with the `200` status

#### GET /folders/tree
- :warning: added the new `image` enum value to the `data/items/resource_type` response property for the response status `200`
- :warning: added the new `network` enum value to the `data/items/resource_type` response property for the response status `200`
- :warning: deleted the `query` request parameter `cluster_id`
- added the optional property `data/items/access` to the response with the `200` status
- removed the optional property `data/items/cluster_id` from the response with the `200` status

#### GET /folders/{id}
- :warning: added the new `image` enum value to the `data/resource_type` response property for the response status `200`
- :warning: added the new `network` enum value to the `data/resource_type` response property for the response status `200`
- added the optional property `data/access` to the response with the `200` status
- removed the optional property `data/cluster_id` from the response with the `200` status

#### PATCH /folders/{id}
- :warning: added the new `image` enum value to the `data/resource_type` response property for the response status `200`
- :warning: added the new `network` enum value to the `data/resource_type` response property for the response status `200`
- added the non-success response with the status `413`
- added the optional property `data/access` to the response with the `200` status
- removed the optional property `data/cluster_id` from the response with the `200` status

#### GET /folders/{id}/ancestors
- :warning: added the new `image` enum value to the `data/items/resource_type` response property for the response status `200`
- :warning: added the new `network` enum value to the `data/items/resource_type` response property for the response status `200`
- added the optional property `data/items/access` to the response with the `200` status
- removed the optional property `data/items/cluster_id` from the response with the `200` status

#### GET /folders/{id}/delete-preview
- endpoint added

#### GET /folders/{id}/move-preview
- endpoint added

#### PATCH /folders/{id}/parent
- :warning: added the new `image` enum value to the `data/resource_type` response property for the response status `200`
- :warning: added the new `network` enum value to the `data/resource_type` response property for the response status `200`
- added the non-success response with the status `413`
- added the optional property `data/access` to the response with the `200` status
- removed the optional property `data/cluster_id` from the response with the `200` status

#### GET /groups/{id}
- endpoint added

#### PATCH /groups/{id}
- endpoint added

#### GET /groups/{id}/members
- endpoint added

#### GET /identity-providers
- :warning: added the new `active_directory` enum value to the `data/items/provider_type` response property for the response status `200`
- :warning: added the new `ldap` enum value to the `data/items/provider_type` response property for the response status `200`
- added the optional property `data/items/config/bind_dn` to the response with the `200` status
- added the optional property `data/items/config/ca_cert` to the response with the `200` status
- added the optional property `data/items/config/email_attr` to the response with the `200` status
- added the optional property `data/items/config/group_base_dn` to the response with the `200` status
- added the optional property `data/items/config/group_filter` to the response with the `200` status
- added the optional property `data/items/config/group_member_attr` to the response with the `200` status
- added the optional property `data/items/config/groups_claim` to the response with the `200` status
- added the optional property `data/items/config/host` to the response with the `200` status
- added the optional property `data/items/config/insecure_skip_verify` to the response with the `200` status
- added the optional property `data/items/config/security` to the response with the `200` status
- added the optional property `data/items/config/user_base_dn` to the response with the `200` status
- added the optional property `data/items/config/user_filter` to the response with the `200` status
- added the optional property `data/items/config/username_attr` to the response with the `200` status

#### POST /identity-providers
- :warning: added the new `active_directory` enum value to the `data/provider_type` response property for the response status `200`
- :warning: added the new `ldap` enum value to the `data/provider_type` response property for the response status `200`
- added the new optional request property `config/bind_dn`
- added the new optional request property `config/ca_cert`
- added the new optional request property `config/email_attr`
- added the new optional request property `config/group_base_dn`
- added the new optional request property `config/group_filter`
- added the new optional request property `config/group_member_attr`
- added the new optional request property `config/groups_claim`
- added the new optional request property `config/host`
- added the new optional request property `config/insecure_skip_verify`
- added the new optional request property `config/security`
- added the new optional request property `config/user_base_dn`
- added the new optional request property `config/user_filter`
- added the new optional request property `config/username_attr`
- the request property `client_id` became optional
- the request property `client_secret` became optional
- added the new `active_directory` enum value to the request property `provider_type`
- added the new `ldap` enum value to the request property `provider_type`
- added the non-success response with the status `413`
- added the optional property `data/config/bind_dn` to the response with the `200` status
- added the optional property `data/config/ca_cert` to the response with the `200` status
- added the optional property `data/config/email_attr` to the response with the `200` status
- added the optional property `data/config/group_base_dn` to the response with the `200` status
- added the optional property `data/config/group_filter` to the response with the `200` status
- added the optional property `data/config/group_member_attr` to the response with the `200` status
- added the optional property `data/config/groups_claim` to the response with the `200` status
- added the optional property `data/config/host` to the response with the `200` status
- added the optional property `data/config/insecure_skip_verify` to the response with the `200` status
- added the optional property `data/config/security` to the response with the `200` status
- added the optional property `data/config/user_base_dn` to the response with the `200` status
- added the optional property `data/config/user_filter` to the response with the `200` status
- added the optional property `data/config/username_attr` to the response with the `200` status

#### GET /identity-providers/{id}
- :warning: added the new `active_directory` enum value to the `data/provider_type` response property for the response status `200`
- :warning: added the new `ldap` enum value to the `data/provider_type` response property for the response status `200`
- added the optional property `data/config/bind_dn` to the response with the `200` status
- added the optional property `data/config/ca_cert` to the response with the `200` status
- added the optional property `data/config/email_attr` to the response with the `200` status
- added the optional property `data/config/group_base_dn` to the response with the `200` status
- added the optional property `data/config/group_filter` to the response with the `200` status
- added the optional property `data/config/group_member_attr` to the response with the `200` status
- added the optional property `data/config/groups_claim` to the response with the `200` status
- added the optional property `data/config/host` to the response with the `200` status
- added the optional property `data/config/insecure_skip_verify` to the response with the `200` status
- added the optional property `data/config/security` to the response with the `200` status
- added the optional property `data/config/user_base_dn` to the response with the `200` status
- added the optional property `data/config/user_filter` to the response with the `200` status
- added the optional property `data/config/username_attr` to the response with the `200` status

#### PATCH /identity-providers/{id}
- :warning: added the new `active_directory` enum value to the `data/provider_type` response property for the response status `200`
- :warning: added the new `ldap` enum value to the `data/provider_type` response property for the response status `200`
- added the new optional request property `config/bind_dn`
- added the new optional request property `config/ca_cert`
- added the new optional request property `config/email_attr`
- added the new optional request property `config/group_base_dn`
- added the new optional request property `config/group_filter`
- added the new optional request property `config/group_member_attr`
- added the new optional request property `config/groups_claim`
- added the new optional request property `config/host`
- added the new optional request property `config/insecure_skip_verify`
- added the new optional request property `config/security`
- added the new optional request property `config/user_base_dn`
- added the new optional request property `config/user_filter`
- added the new optional request property `config/username_attr`
- the request property `client_id` became optional
- added the non-success response with the status `413`
- added the optional property `data/config/bind_dn` to the response with the `200` status
- added the optional property `data/config/ca_cert` to the response with the `200` status
- added the optional property `data/config/email_attr` to the response with the `200` status
- added the optional property `data/config/group_base_dn` to the response with the `200` status
- added the optional property `data/config/group_filter` to the response with the `200` status
- added the optional property `data/config/group_member_attr` to the response with the `200` status
- added the optional property `data/config/groups_claim` to the response with the `200` status
- added the optional property `data/config/host` to the response with the `200` status
- added the optional property `data/config/insecure_skip_verify` to the response with the `200` status
- added the optional property `data/config/security` to the response with the `200` status
- added the optional property `data/config/user_base_dn` to the response with the `200` status
- added the optional property `data/config/user_filter` to the response with the `200` status
- added the optional property `data/config/username_attr` to the response with the `200` status

#### POST /identity-providers/{id}/disable
- :warning: added the new `active_directory` enum value to the `data/provider_type` response property for the response status `200`
- :warning: added the new `ldap` enum value to the `data/provider_type` response property for the response status `200`
- added the optional property `data/config/bind_dn` to the response with the `200` status
- added the optional property `data/config/ca_cert` to the response with the `200` status
- added the optional property `data/config/email_attr` to the response with the `200` status
- added the optional property `data/config/group_base_dn` to the response with the `200` status
- added the optional property `data/config/group_filter` to the response with the `200` status
- added the optional property `data/config/group_member_attr` to the response with the `200` status
- added the optional property `data/config/groups_claim` to the response with the `200` status
- added the optional property `data/config/host` to the response with the `200` status
- added the optional property `data/config/insecure_skip_verify` to the response with the `200` status
- added the optional property `data/config/security` to the response with the `200` status
- added the optional property `data/config/user_base_dn` to the response with the `200` status
- added the optional property `data/config/user_filter` to the response with the `200` status
- added the optional property `data/config/username_attr` to the response with the `200` status

#### POST /identity-providers/{id}/enable
- :warning: added the new `active_directory` enum value to the `data/provider_type` response property for the response status `200`
- :warning: added the new `ldap` enum value to the `data/provider_type` response property for the response status `200`
- added the optional property `data/config/bind_dn` to the response with the `200` status
- added the optional property `data/config/ca_cert` to the response with the `200` status
- added the optional property `data/config/email_attr` to the response with the `200` status
- added the optional property `data/config/group_base_dn` to the response with the `200` status
- added the optional property `data/config/group_filter` to the response with the `200` status
- added the optional property `data/config/group_member_attr` to the response with the `200` status
- added the optional property `data/config/groups_claim` to the response with the `200` status
- added the optional property `data/config/host` to the response with the `200` status
- added the optional property `data/config/insecure_skip_verify` to the response with the `200` status
- added the optional property `data/config/security` to the response with the `200` status
- added the optional property `data/config/user_base_dn` to the response with the `200` status
- added the optional property `data/config/user_filter` to the response with the `200` status
- added the optional property `data/config/username_attr` to the response with the `200` status

#### GET /identity-providers/{id}/groups
- endpoint added

#### POST /identity-providers/{id}/groups
- endpoint added

#### GET /identity-providers/{id}/scim
- endpoint added

#### POST /identity-providers/{id}/scim/disable
- endpoint added

#### POST /identity-providers/{id}/scim/enable
- endpoint added

#### POST /identity-providers/{id}/scim/tokens
- endpoint added

#### DELETE /identity-providers/{id}/scim/tokens/{tid}
- endpoint added

#### GET /images
- endpoint added

#### POST /images
- endpoint added

#### DELETE /images/{id}
- endpoint added

#### GET /images/{id}
- endpoint added

#### PATCH /images/{id}
- endpoint added

#### PATCH /images/{id}/folder
- endpoint added

#### GET /images/{id}/folder-preview
- endpoint added

#### POST /install-media/answer-file
- added the non-success response with the status `413`

#### POST /install-media/seed-image
- added the non-success response with the status `413`

#### GET /iscsi/targets/{id}
- added the optional property `data/nodes/items/errors` to the response with the `200` status
- added the optional property `data/other_nodes` to the response with the `200` status

#### PUT /iscsi/targets/{id}
- added the non-success response with the status `413`
- added the optional property `data/nodes/items/errors` to the response with the `200` status
- added the optional property `data/other_nodes` to the response with the `200` status

#### GET /license
- added the optional property `data/installation_id` to the response with the `200` status

#### PUT /license
- added the non-success response with the status `413`
- added the optional property `data/installation_id` to the response with the `200` status

#### GET /me/ai-clients
- added the optional property `data/items/last_used_at` to the response with the `200` status
- added the optional property `data/items/paused` to the response with the `200` status

#### DELETE /me/ai-clients/{client_id}
- added the non-success response with the status `409`

#### PUT /me/ai-clients/{client_id}
- added the non-success response with the status `413`
- added the optional property `data/last_used_at` to the response with the `200` status
- added the optional property `data/paused` to the response with the `200` status

#### GET /me/permissions
- api tag `access` added
- api tag `bindings` removed
- added the optional property `data/fleet_admin` to the response with the `200` status
- added the optional property `data/permissions` to the response with the `200` status
- removed the optional property `data/scopes` from the response with the `200` status

#### POST /me/privileges
- endpoint added

#### GET /metallo-reporting
- endpoint added

#### PUT /metallo-reporting
- endpoint added

#### GET /metallo-reporting/export
- endpoint added

#### GET /metallo-reporting/preview
- endpoint added

#### GET /networks
- added the optional property `data/items/folder_id` to the response with the `200` status
- added the optional property `data/items/other_clusters` to the response with the `200` status
- added the optional property `data/items/other_router` to the response with the `200` status
- added the optional property `data/items/outbound/cluster_external_ips` to the response with the `200` status
- response property `data/items/other_cluster_count` deprecated

#### POST /networks
- added the non-success response with the status `413`
- added the optional property `data/folder_id` to the response with the `200` status
- added the optional property `data/other_clusters` to the response with the `200` status
- added the optional property `data/other_router` to the response with the `200` status
- added the optional property `data/outbound/cluster_external_ips` to the response with the `200` status
- response property `data/other_cluster_count` deprecated

#### GET /networks/{id}
- added the optional property `data/folder_id` to the response with the `200` status
- added the optional property `data/other_clusters` to the response with the `200` status
- added the optional property `data/other_router` to the response with the `200` status
- added the optional property `data/outbound/cluster_external_ips` to the response with the `200` status
- response property `data/other_cluster_count` deprecated

#### PATCH /networks/{id}
- added the non-success response with the status `413`
- added the optional property `data/folder_id` to the response with the `200` status
- added the optional property `data/other_clusters` to the response with the `200` status
- added the optional property `data/other_router` to the response with the `200` status
- added the optional property `data/outbound/cluster_external_ips` to the response with the `200` status
- response property `data/other_cluster_count` deprecated

#### PATCH /networks/{id}/folder
- endpoint added

#### GET /networks/{id}/folder-preview
- endpoint added

#### PATCH /networks/{id}/ports/{portId}
- added the non-success response with the status `413`

#### PATCH /networks/{id}/ports/{portId}/qos
- added the non-success response with the status `413`

#### GET /networks/{id}/usage
- endpoint added

#### GET /nodes
- added the new optional `query` request parameter `cluster_id`
- added the non-success response with the status `400`
- added the optional property `data/items/booted_at` to the response with the `200` status
- added the optional property `data/items/cpu_features` to the response with the `200` status
- added the optional property `data/items/cpu_mhz` to the response with the `200` status
- added the optional property `data/items/cpu_models` to the response with the `200` status
- added the optional property `data/items/cpu_vendor` to the response with the `200` status
- added the optional property `data/items/disk_model` to the response with the `200` status
- added the optional property `data/items/iscsi_error` to the response with the `200` status
- added the optional property `data/items/wg_address` to the response with the `200` status
- added the optional property `data/items/wg_public_key` to the response with the `200` status

#### GET /nodes/{id}
- added the optional property `data/booted_at` to the response with the `200` status
- added the optional property `data/cpu_features` to the response with the `200` status
- added the optional property `data/cpu_mhz` to the response with the `200` status
- added the optional property `data/cpu_models` to the response with the `200` status
- added the optional property `data/cpu_vendor` to the response with the `200` status
- added the optional property `data/disk_model` to the response with the `200` status
- added the optional property `data/iscsi_error` to the response with the `200` status
- added the optional property `data/wg_address` to the response with the `200` status
- added the optional property `data/wg_public_key` to the response with the `200` status

#### POST /nodes/{id}/disks/wipe
- added the non-success response with the status `413`
- added the optional property `data/disk_id` to the response with the `202` status

#### GET /nodes/{id}/iscsi
- added the optional property `data/error` to the response with the `200` status
- added the optional property `data/sessions/items/error` to the response with the `200` status

#### POST /nodes/{id}/iscsi/rescan
- endpoint added

#### GET /nodes/{id}/maintenance/check
- :warning: the response property `data` became nullable for the status `200`
- added the optional property `data/others_blocked` to the response with the `200` status

#### GET /nodes/{id}/metrics
- added the optional property `data/other_nodes` to the response with the `200` status

#### POST /nodes/{id}/move
- endpoint added

#### POST /nodes/{id}/support/open
- added the non-success response with the status `413`

#### POST /nodes/{id}/support/requests/{rid}/accept
- added the non-success response with the status `413`

#### GET /nodes/{id}/update/available
- :warning: the response property `data` became nullable for the status `200`

#### POST /nodes/{id}/update/install
- added the non-success response with the status `413`

#### GET /permissions
- endpoint added

#### POST /permissions
- endpoint added

#### GET /permissions/effective
- endpoint added

#### DELETE /permissions/{id}
- endpoint added

#### PATCH /permissions/{id}
- endpoint added

#### GET /privileges
- endpoint added

#### GET /product-analytics
- endpoint added

#### POST /reserved-ips
- added the non-success response with the status `413`

#### PATCH /reserved-ips/{id}
- added the non-success response with the status `413`

#### GET /roles
- api tag `access` added
- api tag `roles` removed
- added the optional property `data/items/builtin` to the response with the `200` status
- added the optional property `data/items/created_at` to the response with the `200` status
- added the optional property `data/items/id` to the response with the `200` status
- added the optional property `data/items/other_permissions` to the response with the `200` status
- added the optional property `data/items/permissions` to the response with the `200` status
- added the optional property `data/items/updated_at` to the response with the `200` status
- removed the optional property `data/items/display_name` from the response with the `200` status
- removed the optional property `data/items/fleet_only` from the response with the `200` status
- removed the optional property `data/items/scope_kinds` from the response with the `200` status

#### POST /roles
- endpoint added

#### DELETE /roles/{id}
- endpoint added

#### GET /roles/{id}
- endpoint added

#### PATCH /roles/{id}
- endpoint added

#### GET /routers
- added the optional property `data/items/cluster_ids` to the response with the `200` status
- added the optional property `data/items/folder_id` to the response with the `200` status
- added the optional property `data/items/gateway/cluster_gateways` to the response with the `200` status
- added the optional property `data/items/gateway/other_nodes` to the response with the `200` status
- added the optional property `data/items/other_cluster_count` to the response with the `200` status
- added the optional property `data/items/other_clusters` to the response with the `200` status
- added the optional property `data/items/other_networks` to the response with the `200` status

#### POST /routers
- added the new optional request property `cluster_ids`
- added the non-success response with the status `413`
- added the optional property `data/cluster_ids` to the response with the `200` status
- added the optional property `data/folder_id` to the response with the `200` status
- added the optional property `data/gateway/cluster_gateways` to the response with the `200` status
- added the optional property `data/gateway/other_nodes` to the response with the `200` status
- added the optional property `data/other_cluster_count` to the response with the `200` status
- added the optional property `data/other_clusters` to the response with the `200` status
- added the optional property `data/other_networks` to the response with the `200` status

#### GET /routers/{id}
- added the optional property `data/cluster_ids` to the response with the `200` status
- added the optional property `data/folder_id` to the response with the `200` status
- added the optional property `data/gateway/cluster_gateways` to the response with the `200` status
- added the optional property `data/gateway/other_nodes` to the response with the `200` status
- added the optional property `data/other_cluster_count` to the response with the `200` status
- added the optional property `data/other_clusters` to the response with the `200` status
- added the optional property `data/other_networks` to the response with the `200` status

#### PATCH /routers/{id}
- endpoint added

#### PATCH /routers/{id}/folder
- endpoint added

#### GET /routers/{id}/folder-preview
- endpoint added

#### DELETE /routers/{id}/gateway
- added the optional property `data/cluster_ids` to the response with the `200` status
- added the optional property `data/folder_id` to the response with the `200` status
- added the optional property `data/gateway/cluster_gateways` to the response with the `200` status
- added the optional property `data/gateway/other_nodes` to the response with the `200` status
- added the optional property `data/other_cluster_count` to the response with the `200` status
- added the optional property `data/other_clusters` to the response with the `200` status
- added the optional property `data/other_networks` to the response with the `200` status

#### PUT /routers/{id}/gateway
- added the new optional request property `cluster_gateways`
- added the non-success response with the status `413`
- added the optional property `data/cluster_ids` to the response with the `200` status
- added the optional property `data/folder_id` to the response with the `200` status
- added the optional property `data/gateway/cluster_gateways` to the response with the `200` status
- added the optional property `data/gateway/other_nodes` to the response with the `200` status
- added the optional property `data/other_cluster_count` to the response with the `200` status
- added the optional property `data/other_clusters` to the response with the `200` status
- added the optional property `data/other_networks` to the response with the `200` status

#### POST /routers/{id}/interfaces
- added the non-success response with the status `413`

#### PATCH /routers/{id}/name
- added the non-success response with the status `413`
- added the optional property `data/cluster_ids` to the response with the `200` status
- added the optional property `data/folder_id` to the response with the `200` status
- added the optional property `data/gateway/cluster_gateways` to the response with the `200` status
- added the optional property `data/gateway/other_nodes` to the response with the `200` status
- added the optional property `data/other_cluster_count` to the response with the `200` status
- added the optional property `data/other_clusters` to the response with the `200` status
- added the optional property `data/other_networks` to the response with the `200` status

#### POST /routers/{id}/routes
- added the non-success response with the status `413`

#### GET /routers/{id}/usage
- endpoint added

#### DELETE /routers/{id}/vpn
- added the non-success response with the status `422`
- removed the non-success response with the status `503`

#### GET /routers/{id}/vpn
- added the non-success response with the status `422`
- removed the non-success response with the status `503`

#### PATCH /routers/{id}/vpn
- added the non-success response with the status `413`
- added the non-success response with the status `422`
- removed the non-success response with the status `503`

#### PUT /routers/{id}/vpn
- added the new optional request property `oneOf[#/components/schemas/EnableVPNRequest]/cluster_id`
- added the non-success response with the status `413`
- removed the non-success response with the status `503`

#### GET /routers/{id}/vpn/connections
- added the non-success response with the status `422`
- removed the non-success response with the status `503`

#### POST /routers/{id}/vpn/connections
- added the non-success response with the status `413`
- removed the non-success response with the status `503`

#### DELETE /routers/{id}/vpn/connections/{connectionId}
- added the non-success response with the status `422`
- removed the non-success response with the status `503`

#### PUT /routers/{id}/vpn/connections/{connectionId}
- added the non-success response with the status `413`
- removed the non-success response with the status `503`

#### DELETE /routers/{id}/vpn/remote-access
- added the non-success response with the status `422`
- removed the non-success response with the status `503`

#### GET /routers/{id}/vpn/remote-access
- added the non-success response with the status `422`
- removed the non-success response with the status `503`

#### PUT /routers/{id}/vpn/remote-access
- added the non-success response with the status `413`
- removed the non-success response with the status `503`

#### GET /routers/{id}/vpn/remote-access/clients
- added the non-success response with the status `422`
- removed the non-success response with the status `503`

#### POST /routers/{id}/vpn/remote-access/clients
- added the non-success response with the status `413`
- removed the non-success response with the status `503`

#### DELETE /routers/{id}/vpn/remote-access/clients/{clientId}
- added the non-success response with the status `422`
- removed the non-success response with the status `503`

#### PATCH /routers/{id}/vpn/remote-access/clients/{clientId}
- added the non-success response with the status `413`
- added the non-success response with the status `422`
- removed the non-success response with the status `503`

#### GET /routers/{id}/vpn/remote-access/clients/{clientId}/config
- added the non-success response with the status `422`
- removed the non-success response with the status `503`

#### POST /routers/{id}/vpn/restart
- added the non-success response with the status `422`
- removed the non-success response with the status `503`

#### GET /routers/{id}/vpn/status
- added the non-success response with the status `422`
- removed the non-success response with the status `503`

#### GET /security-groups
- added the optional property `data/items/folder_id` to the response with the `200` status

#### POST /security-groups
- added the non-success response with the status `413`
- added the optional property `data/folder_id` to the response with the `200` status

#### GET /security-groups/{id}
- added the optional property `data/folder_id` to the response with the `200` status

#### PATCH /security-groups/{id}
- added the non-success response with the status `413`
- added the optional property `data/folder_id` to the response with the `200` status

#### PATCH /security-groups/{id}/folder
- endpoint added

#### GET /security-groups/{id}/folder-preview
- endpoint added

#### POST /security-groups/{id}/ports
- added the non-success response with the status `413`

#### POST /security-groups/{id}/rules
- added the non-success response with the status `413`

#### GET /service-accounts
- added the optional property `data/items/ai_paused` to the response with the `200` status

#### POST /service-accounts
- added the non-success response with the status `413`
- added the optional property `data/ai_paused` to the response with the `200` status

#### GET /service-accounts/{id}
- added the optional property `data/ai_paused` to the response with the `200` status

#### PUT /service-accounts/{id}/ai-capabilities
- added the non-success response with the status `413`
- added the optional property `data/ai_paused` to the response with the `200` status

#### GET /service-accounts/{id}/api-keys
- endpoint added

#### POST /service-accounts/{id}/api-keys
- endpoint added

#### DELETE /service-accounts/{id}/api-keys/{keyId}
- endpoint added

#### GET /service-accounts/{id}/bindings
- :warning: api path removed without deprecation

#### PUT /service-accounts/{id}/bindings
- :warning: api path removed without deprecation

#### POST /setup-tokens
- added the non-success response with the status `413`

#### POST /setup-tokens/redeem
- added the new optional request property `oneOf[#/components/schemas/redeemSetupTokenBody]/wg_public_key`
- added the non-success response with the status `413`
- added the optional property `data/tunnel` to the response with the `200` status

#### POST /setup-tokens/trust
- added the non-success response with the status `413`

#### POST /setup/admin
- added the non-success response with the status `413`
- added the optional property `data/mfa_enrolled` to the response with the `200` status
- added the optional property `data/password_link` to the response with the `200` status
- added the optional property `data/provisioned` to the response with the `200` status

#### POST /setup/code
- added the non-success response with the status `413`

#### PATCH /snapshots/{sid}
- added the non-success response with the status `413`

#### GET /storage-endpoints
- :warning: api path removed without deprecation

#### POST /storage-endpoints
- :warning: api path removed without deprecation

#### GET /storage-endpoints/names
- :warning: api path removed without deprecation

#### DELETE /storage-endpoints/{id}
- :warning: api path removed without deprecation

#### GET /storage-endpoints/{id}
- :warning: api path removed without deprecation

#### PUT /storage-endpoints/{id}
- :warning: api path removed without deprecation

#### POST /storage-endpoints/{id}/test
- :warning: api path removed without deprecation

#### POST /storage-endpoints/{id}/test-location
- :warning: api path removed without deprecation

#### GET /tasks
- added the optional property `data/items/cluster_id` to the response with the `200` status
- added the optional property `data/items/initiator` to the response with the `200` status
- added the optional property `data/items/object_id` to the response with the `200` status

#### GET /tasks/{id}
- added the optional property `data/cluster_id` to the response with the `200` status
- added the optional property `data/initiator` to the response with the `200` status
- added the optional property `data/object_id` to the response with the `200` status

#### GET /updates/catalog
- :warning: the response property `data/entries/items/` became nullable for the status `200`

#### GET /uplinks
- added the optional property `data/items/other_networks` to the response with the `200` status

#### POST /uplinks
- added the non-success response with the status `413`
- added the optional property `data/other_networks` to the response with the `200` status

#### GET /uplinks/{id}
- added the optional property `data/other_networks` to the response with the `200` status

#### PATCH /uplinks/{id}
- added the non-success response with the status `413`
- added the optional property `data/other_nodes` to the response with the `200` status
- added the optional property `data/uplink/other_networks` to the response with the `200` status

#### PATCH /uplinks/{id}/name
- added the non-success response with the status `413`
- added the optional property `data/other_networks` to the response with the `200` status

#### GET /uplinks/{id}/nodes
- added the optional property `other_nodes` to the response with the `200` status

#### POST /uplinks/{id}/nodes
- added the non-success response with the status `413`

#### PUT /uplinks/{id}/nodes/{nodeId}
- added the non-success response with the status `413`

#### GET /users
- added the optional property `data/items/mfa_enrolled` to the response with the `200` status
- added the optional property `data/items/password_link` to the response with the `200` status
- added the optional property `data/items/provisioned` to the response with the `200` status

#### POST /users
- the request property `password` became optional
- request property `password` deprecated
- the `password` request property's minLength was unset from `8`
- added the non-success response with the status `413`
- added the optional property `data/mfa_enrolled` to the response with the `200` status
- added the optional property `data/password_link` to the response with the `200` status
- added the optional property `data/provisioned` to the response with the `200` status

#### GET /users/me
- added the optional property `data/mfa_enrolled` to the response with the `200` status
- added the optional property `data/password_link` to the response with the `200` status
- added the optional property `data/provisioned` to the response with the `200` status

#### GET /users/me/api-tokens
- endpoint added

#### POST /users/me/api-tokens
- endpoint added

#### DELETE /users/me/api-tokens/{id}
- endpoint added

#### DELETE /users/me/mfa
- endpoint added

#### GET /users/me/mfa
- endpoint added

#### POST /users/me/mfa/passkeys
- endpoint added

#### POST /users/me/mfa/passkeys/challenge
- endpoint added

#### POST /users/me/mfa/passkeys/options
- endpoint added

#### DELETE /users/me/mfa/passkeys/{id}
- endpoint added

#### POST /users/me/mfa/recovery-codes
- endpoint added

#### DELETE /users/me/mfa/totp
- endpoint added

#### POST /users/me/mfa/totp
- endpoint added

#### PUT /users/me/mfa/totp
- endpoint added

#### PUT /users/me/password
- added the non-success response with the status `403`
- added the non-success response with the status `413`

#### GET /users/me/sessions
- endpoint added

#### GET /users/me/sessions/current
- endpoint added

#### POST /users/me/sessions/current/activity
- endpoint added

#### DELETE /users/me/sessions/{id}
- endpoint added

#### POST /users/me/terms
- added the non-success response with the status `413`
- added the optional property `data/mfa_enrolled` to the response with the `200` status
- added the optional property `data/password_link` to the response with the `200` status
- added the optional property `data/provisioned` to the response with the `200` status

#### GET /users/mfa-policy
- endpoint added

#### PUT /users/mfa-policy
- endpoint added

#### GET /users/session-policy
- endpoint added

#### PUT /users/session-policy
- endpoint added

#### PATCH /users/{id}
- added the non-success response with the status `413`
- added the optional property `data/mfa_enrolled` to the response with the `200` status
- added the optional property `data/password_link` to the response with the `200` status
- added the optional property `data/provisioned` to the response with the `200` status

#### GET /users/{id}/api-tokens
- endpoint added

#### DELETE /users/{id}/api-tokens/{tid}
- endpoint added

#### GET /users/{id}/bindings
- :warning: api path removed without deprecation

#### PUT /users/{id}/bindings
- :warning: api path removed without deprecation

#### GET /users/{id}/groups
- endpoint added

#### DELETE /users/{id}/mfa
- endpoint added

#### PUT /users/{id}/password
- :warning: removed the success response with the status `204`
- endpoint deprecated
- the request property `password` became optional
- request property `password` deprecated
- the `password` request property's minLength was unset from `8`
- added the non-success response with the status `413`
- removed the non-success response with the status `404`
- removed the non-success response with the status `409`
- removed the non-success response with the status `500`

#### POST /users/{id}/password-link
- endpoint added

#### DELETE /users/{id}/sessions
- endpoint added

#### GET /vms
- added the new optional `query` request parameter `cluster_id`
- added the non-success response with the status `400`
- added the optional property `data/items/cluster_id` to the response with the `200` status
- added the optional property `data/items/cpu_baseline` to the response with the `200` status
- added the optional property `data/items/cpu_limit_mhz` to the response with the `200` status
- added the optional property `data/items/disks/items/image_id` to the response with the `200` status
- added the optional property `data/items/disks/items/inaccessible` to the response with the `200` status
- added the optional property `data/items/disks/items/iops_limit` to the response with the `200` status
- added the optional property `data/items/disks/items/throughput_limit_mbs` to the response with the `200` status
- added the optional property `data/items/inaccessible` to the response with the `200` status
- added the optional property `data/items/max_cpu_mhz` to the response with the `200` status
- added the optional property `data/items/plugin` to the response with the `200` status

#### POST /vms
- added the new optional request property `cpu_limit_mhz`
- added the new optional request property `disks/items/image_disk`
- added the new optional request property `disks/items/image_id`
- added the new optional request property `disks/items/iops_limit`
- added the new optional request property `disks/items/throughput_limit_mbs`
- added the new optional request property `folder_id`
- added the non-success response with the status `413`

#### GET /vms/{id}
- added the optional property `data/cluster_id` to the response with the `200` status
- added the optional property `data/cpu_baseline` to the response with the `200` status
- added the optional property `data/cpu_limit_mhz` to the response with the `200` status
- added the optional property `data/disks/items/image_id` to the response with the `200` status
- added the optional property `data/disks/items/inaccessible` to the response with the `200` status
- added the optional property `data/disks/items/iops_limit` to the response with the `200` status
- added the optional property `data/disks/items/throughput_limit_mbs` to the response with the `200` status
- added the optional property `data/inaccessible` to the response with the `200` status
- added the optional property `data/max_cpu_mhz` to the response with the `200` status
- added the optional property `data/plugin` to the response with the `200` status

#### PATCH /vms/{id}
- added the new optional `query` request parameter `delete_disks`
- added the new optional request property `cpu_limit_mhz`
- added the new optional request property `disks/items/image_disk`
- added the new optional request property `disks/items/image_id`
- added the new optional request property `disks/items/iops_limit`
- added the new optional request property `disks/items/throughput_limit_mbs`
- added the non-success response with the status `413`

#### GET /vms/{id}/backups
- :warning: api path removed without deprecation

#### POST /vms/{id}/backups
- :warning: api path removed without deprecation

#### POST /vms/{id}/clone
- added the non-success response with the status `413`

#### PUT /vms/{id}/cloud-init
- added the non-success response with the status `413`

#### POST /vms/{id}/devices
- added the non-success response with the status `413`

#### PATCH /vms/{id}/folder
- added the non-success response with the status `413`
- added the optional property `data/cluster_id` to the response with the `200` status
- added the optional property `data/cpu_baseline` to the response with the `200` status
- added the optional property `data/cpu_limit_mhz` to the response with the `200` status
- added the optional property `data/disks/items/image_id` to the response with the `200` status
- added the optional property `data/disks/items/inaccessible` to the response with the `200` status
- added the optional property `data/disks/items/iops_limit` to the response with the `200` status
- added the optional property `data/disks/items/throughput_limit_mbs` to the response with the `200` status
- added the optional property `data/inaccessible` to the response with the `200` status
- added the optional property `data/max_cpu_mhz` to the response with the `200` status
- added the optional property `data/plugin` to the response with the `200` status

#### GET /vms/{id}/folder-preview
- endpoint added

#### POST /vms/{id}/guest/exec
- added the non-success response with the status `413`

#### PUT /vms/{id}/guest/files
- added the non-success response with the status `413`

#### PUT /vms/{id}/ha
- added the non-success response with the status `413`
- added the optional property `data/cluster_id` to the response with the `200` status
- added the optional property `data/cpu_baseline` to the response with the `200` status
- added the optional property `data/cpu_limit_mhz` to the response with the `200` status
- added the optional property `data/disks/items/image_id` to the response with the `200` status
- added the optional property `data/disks/items/inaccessible` to the response with the `200` status
- added the optional property `data/disks/items/iops_limit` to the response with the `200` status
- added the optional property `data/disks/items/throughput_limit_mbs` to the response with the `200` status
- added the optional property `data/inaccessible` to the response with the `200` status
- added the optional property `data/max_cpu_mhz` to the response with the `200` status
- added the optional property `data/plugin` to the response with the `200` status

#### GET /vms/{id}/metrics
- added the optional property `data/other_nodes` to the response with the `200` status

#### POST /vms/{id}/migrate
- added the non-success response with the status `413`

#### PATCH /vms/{id}/name
- added the non-success response with the status `413`
- added the optional property `data/cluster_id` to the response with the `200` status
- added the optional property `data/cpu_baseline` to the response with the `200` status
- added the optional property `data/cpu_limit_mhz` to the response with the `200` status
- added the optional property `data/disks/items/image_id` to the response with the `200` status
- added the optional property `data/disks/items/inaccessible` to the response with the `200` status
- added the optional property `data/disks/items/iops_limit` to the response with the `200` status
- added the optional property `data/disks/items/throughput_limit_mbs` to the response with the `200` status
- added the optional property `data/inaccessible` to the response with the `200` status
- added the optional property `data/max_cpu_mhz` to the response with the `200` status
- added the optional property `data/plugin` to the response with the `200` status

#### GET /vms/{id}/screenshot
- endpoint added

#### POST /vms/{id}/snapshots
- added the non-success response with the status `413`
- added the optional property `data/snapshot_id` to the response with the `202` status

#### PUT /vms/{id}/windows-setup
- added the non-success response with the status `413`

#### GET /vpn/gateways
- added the non-success response with the status `422`
- removed the non-success response with the status `503`

## Components
- removed the schema `BackupEnvelope`
- removed the schema `BackupInterface`
- removed the schema `BackupInterfaceListEnvelope`
- removed the schema `BackupListEnvelope`
- removed the schema `BackupRecord`
- removed the schema `ChatMessage`
- removed the schema `ChatResponse`
- removed the schema `ChatResponseEnvelope`
- removed the schema `ChatTaskRef`
- removed the schema `EffectivePermissions`
- removed the schema `EffectivePermissionsEnvelope`
- removed the schema `RoleBinding`
- removed the schema `RoleBindingListEnvelope`
- removed the schema `RoleInfo`
- removed the schema `ScopePermissions`
- removed the schema `StorageEndpoint`
- removed the schema `StorageEndpointCapabilities`
- removed the schema `StorageEndpointCheck`
- removed the schema `StorageEndpointEnvelope`
- removed the schema `StorageEndpointListEnvelope`
- removed the schema `StorageEndpointLockDefault`
- removed the schema `StorageEndpointName`
- removed the schema `StorageEndpointNameListEnvelope`
- removed the schema `StorageEndpointRequest`
- removed the schema `StorageEndpointTestResult`
- removed the schema `StorageEndpointTestResultEnvelope`
- removed the schema `StorageEndpointWebIdentity`
- removed the schema `agentChatRequest`
- removed the schema `createBackupRequest`
- removed the schema `replaceBindingsBody`
- removed the schema `restoreBackupRequest`
- removed the schema `roleBindingBody`
- removed the schema `testBackupLocationRequest`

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
