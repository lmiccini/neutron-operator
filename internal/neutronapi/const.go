// Package neutronapi contains Neutron API service management functionality.
package neutronapi

import (
	"github.com/openstack-k8s-operators/lib-common/modules/storage"
)

const (
	// ServiceName -
	ServiceName = "neutron"
	// ServiceType -
	ServiceType = "network"
	// Database - Name of the database used in CREATE DATABASE statement
	Database = "neutron"

	// DatabaseCRName - Name of the MariaDBDatabase CR
	DatabaseCRName = "neutron"

	// DatabaseUsernamePrefix - used by EnsureMariaDBAccount when a new username
	// is to be generated, e.g. "neutron_e5a4", "neutron_78bc", etc
	DatabaseUsernamePrefix = "neutron"

	// NeutronPublicPort -
	NeutronPublicPort int32 = 9696
	// NeutronInternalPort -
	NeutronInternalPort int32 = 9696

	// NeutronExtraVolTypeUndefined can be used to label an extraMount which
	// is not associated with a specific backend
	NeutronExtraVolTypeUndefined storage.ExtraVolType = "Undefined"
	// NeutronAPI is the definition of the neutron-api group
	NeutronAPI storage.PropagationType = "NeutronAPI"
	// Neutron is the global ServiceType that refers to all the components deployed
	// by the neutron-operator
	Neutron storage.PropagationType = "Neutron"

	// OslomessagingSnippetFileName is the file name of the oslo_messaging.conf
	// snippet taken from the TransportURL secret. It carries the
	// [oslo_messaging_rabbit] settings matching the RabbitMq cluster's queue
	// type (quorum queues, stream fanout). oslo.config merges every file in
	// the --config-dir in lexicographic order, so it loads before
	// 01-neutron.conf (which holds no queue-type rabbit settings) and before
	// 02-neutron-custom.conf, so user-provided configuration overrides the
	// snippet's values.
	OslomessagingSnippetFileName = "00-oslo-messaging.conf"

	// NeutronOVNMetadataAgentSecretKey is the key in external Secret for Neutron OVN Metadata Agent with agent config
	NeutronOVNMetadataAgentSecretKey = "10-neutron-metadata.conf"

	// NeutronOVNAgentSecretKey is the key in external Secret for Neutron OVN Agent with agent config
	NeutronOVNAgentSecretKey = "10-neutron-ovn.conf" // #nosec

	// NeutronDhcpAgentSecretKey is the key in external Secret for Neutron DHCP Agent with agent config
	NeutronDhcpAgentSecretKey = "10-neutron-dhcp.conf"

	// NeutronDhcpAgentOslomessagingSnippetSecretKey is the key in the external
	// Secret for the Neutron DHCP Agent holding the oslo_messaging.conf
	// snippet taken from the TransportURL secret (the [oslo_messaging_rabbit]
	// settings matching the RabbitMq cluster's queue type). The name carries
	// the "-dhcp" infix because the edpm-ansible neutron_dhcp role discovers
	// the Secret's files with a "*dhcp*conf" pattern and flattens every match
	// into the agent's config dir; a plain "00-oslo-messaging.conf" would not
	// match. It sorts before 01-neutron.conf (the EDPM-side default config,
	// which holds no queue-type rabbit settings) and before
	// 10-neutron-dhcp.conf, and EDPM user overrides land in files sorting
	// after it, so user-provided configuration overrides the snippet's values.
	NeutronDhcpAgentOslomessagingSnippetSecretKey = "00-oslo-messaging-dhcp.conf"

	// NeutronSriovAgentSecretKey is the key in external Secret for Neutron SR-IOV Agent with agent config
	NeutronSriovAgentSecretKey = "10-neutron-sriov.conf"

	// NeutronSriovAgentOslomessagingSnippetSecretKey is the key in the external
	// Secret for the Neutron SR-IOV Agent holding the oslo_messaging.conf
	// snippet taken from the TransportURL secret. The name carries the
	// "-sriov" infix because the edpm-ansible neutron_sriov role discovers
	// the Secret's files with a "*sriov*conf" pattern and flattens every
	// match into the agent's config dir; a plain "00-oslo-messaging.conf"
	// would not match. See NeutronDhcpAgentOslomessagingSnippetSecretKey for
	// the sort-order rationale.
	NeutronSriovAgentOslomessagingSnippetSecretKey = "00-oslo-messaging-sriov.conf"

	// TransportConsumerFinalizer is added to transport secrets that
	// NeutronAPI is actively consuming, preventing premature deletion
	// during credential rotation.
	TransportConsumerFinalizer = "openstack.org/neutron-transport-consumer"

	// ACConsumerFinalizer is added to AC secrets that neutron is actively consuming
	ACConsumerFinalizer = "openstack.org/neutronapi-ac-consumer"

	// RPCDeploymentSuffix is appended to the NeutronAPI name to name the
	// neutron-rpc-server Deployment (WSGI strategy only)
	RPCDeploymentSuffix = "rpc"

	// WorkerDeploymentSuffix is appended to the NeutronAPI name to name the
	// background worker (periodic/OVN maintenance) Deployment (WSGI strategy
	// only)
	WorkerDeploymentSuffix = "worker"
)

// DbsyncPropagation keeps track of the DBSync Service Propagation Type
var DbsyncPropagation = []storage.PropagationType{storage.DBSync}

// NeutronAPIPropagation is the  definition of the NeutronAPI propagation group
// It allows the NeutronAPI pod to mount volumes destined to Neutron and NeutronAPI
// ServiceTypes
var NeutronAPIPropagation = []storage.PropagationType{Neutron, NeutronAPI}
