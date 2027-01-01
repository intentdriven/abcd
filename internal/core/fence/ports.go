package fence

// shippedPorts are the ports a launch that runs tests may not listen on, held
// or free: what databases, development servers, model servers and sign-in
// callbacks commonly take.
var shippedPorts = []int{
	1234,  // a model server's default
	1313,  // Hugo
	1420,  // Tauri
	1433,  // SQL Server
	1455,  // a harness's sign-in callback
	1521,  // Oracle
	2181,  // ZooKeeper
	2375,  // Docker, plain
	2376,  // Docker, TLS
	2379,  // etcd
	3000,  // development servers
	3001,  // development servers
	3306,  // MySQL and MariaDB
	4000,  // development servers
	4173,  // Vite preview
	4200,  // Angular
	4321,  // Astro
	5000,  // development servers
	5001,  // development servers
	5173,  // Vite
	5174,  // Vite, the second
	5432,  // PostgreSQL
	5500,  // a static server
	5672,  // RabbitMQ
	5984,  // CouchDB
	6006,  // Storybook
	6274,  // a tool-server inspector
	6277,  // a tool-server inspector's proxy
	6333,  // Qdrant
	6379,  // Redis
	6443,  // a Kubernetes API
	7474,  // Neo4j
	7687,  // Neo4j's protocol
	8000,  // development servers
	8001,  // a cluster proxy
	8025,  // a mail catcher
	8080,  // development servers and sign-in callbacks
	8081,  // Metro and others
	8085,  // a cloud tool's sign-in callback
	8086,  // InfluxDB
	8123,  // ClickHouse
	8200,  // Vault
	8400,  // a cloud tool's sign-in callback
	8443,  // development servers over TLS
	8500,  // Consul
	8787,  // a worker development server
	8888,  // Jupyter
	9000,  // PHP, ClickHouse and others
	9005,  // a cloud tool's sign-in callback
	9042,  // Cassandra
	9090,  // Prometheus
	9092,  // Kafka
	9200,  // Elasticsearch
	9229,  // Node's debugger
	11211, // memcached
	11434, // a model server's default
	15672, // RabbitMQ's console
	19006, // Expo
	24678, // Vite's reload socket
	26257, // CockroachDB
	27017, // MongoDB
	54321, // a local backend's API
	54322, // a local backend's database
}
