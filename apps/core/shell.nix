let
  nixpkgs = fetchTarball
    "https://github.com/NixOS/nixpkgs/archive/refs/tags/24.05.tar.gz";
  pkgs = import nixpkgs { };
in

let
  loki_port = 3100;
  grafana_port = 3300;
  promtail_port = 9080;
  tempo_port = 3200;
  prometheus_port = 9090;
  postgres_port = 5432;
  redis_port = 6379;
  redis_data_dir = "${data_dir}/redis";
  redis_cluster_ports_list = [ 7000 7001 7002 7003 7004 7005 ]; # Standard ports for Redis cluster
  redis_cluster_ports = builtins.map toString redis_cluster_ports_list;
  postgres_data_dir = "${data_dir}/postgres";
  postgres_user = "user";
  postgres_password = "123456";
  postgres_db = "merger";
  data_dir = "./data";
  loki_data_dir = "${data_dir}/loki";
  grafana_data_dir = "${data_dir}/grafana";
  promtail_data_dir = "${data_dir}/promtail";
  tempo_data_dir = "${data_dir}/tempo";
  prometheus_data_dir = "${data_dir}/prometheus";
  logs_dir = "${data_dir}/go_app_logs";
  pid_dir = "${data_dir}/pids";
  prometheusConfig = pkgs.writeText "prometheus.yml" ''
    global:
      scrape_interval: 15s
      evaluation_interval: 15s

    scrape_configs:
      - job_name: 'go_app'
        static_configs:
          - targets: ['localhost:8080']  # Adjust to your Go app's metrics port
      
      # Add Redis monitoring
      - job_name: 'redis'
        static_configs:
          - targets: ['localhost:${toString redis_port}']
  '';

  lokiConfig = pkgs.writeText "loki-config.yaml" ''
    auth_enabled: false

    server:
      http_listen_port: ${toString loki_port}
      grpc_listen_port: 9096

    common:
      path_prefix: ${loki_data_dir}
      storage:
        filesystem:
          chunks_directory: ${loki_data_dir}/chunks
          rules_directory: ${loki_data_dir}/rules
      replication_factor: 1
      ring:
        instance_addr: 127.0.0.1
        kvstore:
          store: inmemory

    schema_config:
      configs:
        - from: 2020-10-24
          store: tsdb
          object_store: filesystem
          schema: v13
          index:
            prefix: index_
            period: 24h

    limits_config:
      allow_structured_metadata: true

    ruler:
      alertmanager_url: http://localhost:9093
  '';

  promtailConfig = pkgs.writeText "promtail-config.yaml" ''
    server:
      http_listen_port: ${toString promtail_port}
      grpc_listen_port: 0
    positions:
      filename: ${promtail_data_dir}/positions.yaml
    clients:
      - url: http://localhost:${toString loki_port}/loki/api/v1/push
    scrape_configs:
      - job_name: api_logs
        static_configs:
          - targets:
              - localhost
            labels:
              job: api
              __path__: ${logs_dir}/app_api_*.log
              
      - job_name: scheduler_logs
        static_configs:
          - targets:
              - localhost
            labels:
              job: scheduler
              __path__: ${logs_dir}/app_scheduler_*.log
      
      # Add Redis logs
      - job_name: redis_logs
        static_configs:
          - targets:
              - localhost
            labels:
              job: redis
              __path__: ${data_dir}/redis*.log
              
      - job_name: journal
        journal:
          max_age: 12h
          labels:
            job: systemd-journal
        relabel_configs:
          - source_labels: ['__journal__systemd_unit']
            target_label: 'unit'
  '';
  tempoConfig = pkgs.writeText "tempo-config.yaml" ''
    server:
      http_listen_port: ${toString tempo_port}

    distributor:
      receivers:
        otlp:
          protocols:
            http:
              endpoint: 0.0.0.0:4318
            grpc:
              endpoint: 0.0.0.0:4317

    ingester:
      max_block_bytes: 1000000
      max_block_duration: 5m

    compactor:
      compaction:
        block_retention: 24h

    storage:
      trace:
        backend: local
        wal:
          path: ${tempo_data_dir}/wal
        local:
          path: ${tempo_data_dir}/blocks
  '';

  grafanaConfig = pkgs.writeText "grafana.ini" ''
    [paths]
    data = ${grafana_data_dir}/data
    logs = ${grafana_data_dir}/logs
    plugins = ${grafana_data_dir}/plugins
    provisioning = ${grafana_data_dir}/provisioning
    
    [auth.anonymous]
    enabled = true
    org_role = Admin

    [security]
    allow_embedding = true
    disable_initial_admin_creation = true
    
    [server]
    http_port = ${toString grafana_port}
    domain = localhost
    enforce_domain = false
    root_url = http://localhost:${toString grafana_port}
    serve_from_sub_path = false
    
    [database]
    type = sqlite3
    path = ${grafana_data_dir}/data/grafana.db
    
    [analytics]
    reporting_enabled = false
    check_for_updates = false
    
    [log]
    mode = console file
    level = info
  '';

  redisConfig = pkgs.writeText "redis.conf" ''
    port ${toString redis_port}
    dir ${redis_data_dir}
    appendonly yes
    protected-mode no
  '';


  startPostgresDetached = pkgs.writeScriptBin "start-postgres-detached" ''
    #!${pkgs.bash}/bin/bash
    
    # Create directories
    WORK_DIR=$(pwd)
    mkdir -p "$WORK_DIR/${postgres_data_dir}/data" "$WORK_DIR/${pid_dir}"
    chmod 700 "$WORK_DIR/${postgres_data_dir}/data"
    
    # Get current user for PostgreSQL admin operations
    CURRENT_USER=$(whoami)
    
    # Initialize the database cluster if it doesn't exist
    if [ ! -f "$WORK_DIR/${postgres_data_dir}/data/PG_VERSION" ]; then
      echo "Initializing PostgreSQL database cluster..."
      ${pkgs.postgresql}/bin/initdb \
        --pgdata="$WORK_DIR/${postgres_data_dir}/data" \
        --locale=en_US.UTF-8 \
        --encoding=UTF8 \
        --auth=trust
      
      # No custom config file - use defaults
      echo "Using default PostgreSQL configuration"
    fi
    
    echo "Starting PostgreSQL on port ${toString postgres_port}..."
    
    # Start PostgreSQL server with socket directory in our project
    nohup ${pkgs.postgresql}/bin/postgres \
      -D "$WORK_DIR/${postgres_data_dir}/data" \
      -k "$WORK_DIR/${postgres_data_dir}" \
      > "$WORK_DIR/${data_dir}/postgres.log" 2>&1 &
    
    PID=$!
    echo $PID > "$WORK_DIR/${pid_dir}/postgres.pid"
    echo "PostgreSQL started with PID $PID. Logs at ${data_dir}/postgres.log"
    
    # Wait for PostgreSQL to be ready
    echo "Waiting for PostgreSQL to initialize..."
    for i in {1..15}; do
      sleep 1
      if ${pkgs.postgresql}/bin/pg_isready -h localhost -p ${toString postgres_port} > /dev/null 2>&1; then
        echo "PostgreSQL is ready"
        break
      fi
      if [ $i -eq 15 ]; then
        echo "Warning: PostgreSQL may not be ready yet"
        exit 1
      else
        echo "Waiting for PostgreSQL... ($i/15)"
      fi
    done
    
    # Only proceed with database setup if PostgreSQL is responding
    if ${pkgs.postgresql}/bin/pg_isready -h localhost -p ${toString postgres_port} > /dev/null 2>&1; then
      # Connect to the default 'postgres' database which is always available
      echo "Connecting to default database to set up users and databases..."
      
      # Check if the user exists - note we need to quote 'user' as it's a reserved keyword
      USER_EXISTS=$(${pkgs.postgresql}/bin/psql -h localhost -p ${toString postgres_port} -U "$CURRENT_USER" -d postgres -tAc "SELECT 1 FROM pg_roles WHERE rolname='${postgres_user}'" 2>/dev/null || echo "")
      
      if [ -z "$USER_EXISTS" ]; then
        echo "Creating user ${postgres_user}..."
        ${pkgs.postgresql}/bin/psql -h localhost -p ${toString postgres_port} -U "$CURRENT_USER" -d postgres -c "CREATE USER \"${postgres_user}\" WITH PASSWORD '${postgres_password}' CREATEDB;"
        if [ $? -ne 0 ]; then
          echo "Failed to create user. See log for details."
        else
          echo "User ${postgres_user} created successfully."
        fi
      else
        echo "User ${postgres_user} already exists."
        # Update password in case it changed
        ${pkgs.postgresql}/bin/psql -h localhost -p ${toString postgres_port} -U "$CURRENT_USER" -d postgres -c "ALTER USER \"${postgres_user}\" WITH PASSWORD '${postgres_password}';"
      fi
      
      # Check if the database exists
      DB_EXISTS=$(${pkgs.postgresql}/bin/psql -h localhost -p ${toString postgres_port} -U "$CURRENT_USER" -d postgres -tAc "SELECT 1 FROM pg_database WHERE datname='${postgres_db}'" 2>/dev/null || echo "")
      
      if [ -z "$DB_EXISTS" ]; then
        echo "Creating database ${postgres_db}..."
        ${pkgs.postgresql}/bin/psql -h localhost -p ${toString postgres_port} -U "$CURRENT_USER" -d postgres -c "CREATE DATABASE ${postgres_db} OWNER \"${postgres_user}\";"
        if [ $? -ne 0 ]; then
          echo "Failed to create database. See log for details."
        else
          echo "Database ${postgres_db} created successfully."
        fi
      else
        echo "Database ${postgres_db} already exists."
        # Make sure the owner is correct
        ${pkgs.postgresql}/bin/psql -h localhost -p ${toString postgres_port} -U "$CURRENT_USER" -d postgres -c "ALTER DATABASE ${postgres_db} OWNER TO \"${postgres_user}\";"
      fi
      
      echo "PostgreSQL setup completed successfully."
      echo "Database: ${postgres_db}"
      echo "User: ${postgres_user}"
      echo "Password: ${postgres_password}"
      echo "Connection string: postgresql://${postgres_user}:${postgres_password}@localhost:${toString postgres_port}/${postgres_db}"
    else
      echo "Warning: PostgreSQL is not responding. Database setup skipped."
    fi
  '';
  resetPostgresDB = pkgs.writeScriptBin "reset-postgres-db" ''
    #!${pkgs.bash}/bin/bash
    
    echo "This will COMPLETELY RESET the database '${postgres_db}'."
    echo "All data will be lost. Are you sure? (y/N)"
    read -r CONFIRM
    
    if [[ "$CONFIRM" != "y" && "$CONFIRM" != "Y" ]]; then
      echo "Operation canceled."
      exit 0
    fi
    
    # Check if PostgreSQL is running
    if ! ${pkgs.postgresql}/bin/pg_isready -h localhost -p ${toString postgres_port} > /dev/null 2>&1; then
      echo "PostgreSQL is not running. Please start it first with 'start-postgres-detached'."
      exit 1
    fi
    
    # Drop and recreate the database
    echo "Dropping database ${postgres_db}..."
    ${pkgs.postgresql}/bin/dropdb -h localhost -p ${toString postgres_port} -U postgres --if-exists ${postgres_db}
    
    echo "Creating database ${postgres_db}..."
    ${pkgs.postgresql}/bin/createdb -h localhost -p ${toString postgres_port} -U postgres -O ${postgres_user} ${postgres_db}
    
    echo "Database reset completed."
    echo "You may need to run your application's migrations again."
  '';
  startPrometheusDetached = pkgs.writeScriptBin "start-prometheus-detached" ''
    #!${pkgs.bash}/bin/bash
    mkdir -p ${prometheus_data_dir} ${pid_dir}
    
    echo "Starting Prometheus on port ${toString prometheus_port}..."
    nohup ${pkgs.prometheus}/bin/prometheus \
      --config.file=${prometheusConfig} \
      --storage.tsdb.path=${prometheus_data_dir} \
      --web.listen-address=:${toString prometheus_port} \
      --web.enable-lifecycle \
      > ${data_dir}/prometheus.log 2>&1 &
    PID=$!
    echo $PID > ${pid_dir}/prometheus.pid
    echo "Prometheus started with PID $PID. Logs at ${data_dir}/prometheus.log"
  '';

  # Create detached start scripts that save PIDs
  startLokiDetached = pkgs.writeScriptBin "start-loki-detached" ''
    #!${pkgs.bash}/bin/bash
    mkdir -p ${loki_data_dir}/{chunks,rules} ${pid_dir}
    
    echo "Starting Loki on port ${toString loki_port}..."
    nohup ${pkgs.grafana-loki}/bin/loki -config.file=${lokiConfig} > ${data_dir}/loki.log 2>&1 &
    PID=$!
    echo $PID > ${pid_dir}/loki.pid
    echo "Loki started with PID $PID. Logs at ${data_dir}/loki.log"
  '';

  startPromtailDetached = pkgs.writeScriptBin "start-promtail-detached" ''
    #!${pkgs.bash}/bin/bash
    mkdir -p ${logs_dir} ${promtail_data_dir} ${pid_dir}
    
    echo "Starting Promtail on port ${toString promtail_port}..."
    nohup ${pkgs.promtail}/bin/promtail -config.file=${promtailConfig} > ${data_dir}/promtail.log 2>&1 &
    PID=$!
    echo $PID > ${pid_dir}/promtail.pid
    echo "Promtail started with PID $PID. Logs at ${data_dir}/promtail.log"
  '';

  startTempoDetached = pkgs.writeScriptBin "start-tempo-detached" ''
    #!${pkgs.bash}/bin/bash
    mkdir -p ${tempo_data_dir}/{wal,blocks} ${pid_dir}
    
    echo "Starting Tempo on port ${toString tempo_port}..."
    nohup ${pkgs.tempo}/bin/tempo -config.file=${tempoConfig} > ${data_dir}/tempo.log 2>&1 &
    PID=$!
    echo $PID > ${pid_dir}/tempo.pid
    echo "Tempo started with PID $PID. Logs at ${data_dir}/tempo.log"
  '';

  startGrafanaDetached = pkgs.writeScriptBin "start-grafana-detached" ''
    #!${pkgs.bash}/bin/bash
    
    # Create all required directories
    mkdir -p ${grafana_data_dir}/{data,logs,plugins,provisioning/datasources} ${pid_dir}
    chmod -R 755 ${grafana_data_dir}
    
    # Create Loki datasource
    cat > ${grafana_data_dir}/provisioning/datasources/loki.yaml << EOF
    apiVersion: 1
    datasources:
      - name: Loki
        type: loki
        access: proxy
        url: http://localhost:${toString loki_port}
        isDefault: true
    EOF
    
    # Create Tempo datasource
    cat > ${grafana_data_dir}/provisioning/datasources/tempo.yaml << EOF
    apiVersion: 1
    datasources:
      - name: Tempo
        type: tempo
        access: proxy
        url: http://localhost:${toString tempo_port}
        uid: tempo
        jsonData:
          httpMethod: GET
          tracesToLogs:
            datasourceUid: loki
            tags: ['job', 'instance', 'service', 'trace_id']
            mappedTags: [{ key: 'service.name', value: 'service' }]
            mapTagNamesEnabled: false
            spanStartTimeShift: '-1h'
            spanEndTimeShift: '1h'
            filterByTraceID: true
            filterBySpanID: false
    EOF

    cat > ${grafana_data_dir}/provisioning/datasources/prometheus.yaml << EOF
    apiVersion: 1
    datasources:
      - name: Prometheus
        type: prometheus
        access: proxy
        url: http://localhost:${toString prometheus_port}
        isDefault: false
    EOF

    # Create Redis datasource
    cat > ${grafana_data_dir}/provisioning/datasources/redis.yaml << EOF
    apiVersion: 1
    datasources:
      - name: Redis
        type: redis-datasource
        access: proxy
        url: redis://localhost:${toString redis_port}
        isDefault: false
    EOF
    
    echo "Starting Grafana on port ${toString grafana_port}..."
    
    # Run Grafana with absolute paths set via environment variables
    WORK_DIR=$(pwd)
    cd ${grafana_data_dir}
    
    # Use absolute paths for everything
    export GF_PATHS_DATA="$WORK_DIR/${grafana_data_dir}/data"
    export GF_PATHS_LOGS="$WORK_DIR/${grafana_data_dir}/logs"
    export GF_PATHS_PLUGINS="$WORK_DIR/${grafana_data_dir}/plugins"
    export GF_PATHS_PROVISIONING="$WORK_DIR/${grafana_data_dir}/provisioning"
    
    # Other critical settings to override defaults
    export GF_SERVER_HTTP_PORT="${toString grafana_port}"
    export GF_SECURITY_ALLOW_EMBEDDING="true"
    export GF_SECURITY_ADMIN_USER="admin"
    export GF_SECURITY_ADMIN_PASSWORD="admin"
    export GF_AUTH_ANONYMOUS_ENABLED="true"
    export GF_AUTH_ANONYMOUS_ORG_ROLE="Admin"
    
    nohup ${pkgs.grafana}/bin/grafana server \
      -homepath ${pkgs.grafana}/share/grafana \
      > "$WORK_DIR/${data_dir}/grafana.log" 2>&1 &
    
    PID=$!
    cd "$WORK_DIR"
    echo $PID > ${pid_dir}/grafana.pid
    
    echo "Grafana started with PID $PID. Logs at ${data_dir}/grafana.log"
    
    # Wait for Grafana to initialize
    echo "Waiting for Grafana to initialize..."
    for i in {1..15}; do
      sleep 2
      if curl -s http://localhost:${toString grafana_port}/api/health > /dev/null 2>&1; then
        echo "Grafana is responding at http://localhost:${toString grafana_port}"
        echo "Default login: admin/admin"
        exit 0
      fi
      
      # Check if process is still running
      if ! kill -0 $PID 2>/dev/null; then
        echo "Grafana process died. Here are the logs:"
        tail -n 30 ${data_dir}/grafana.log
        exit 1
      fi
      
      echo "Still waiting for Grafana... ($i/15)"
    done
    
    echo "Grafana didn't respond in time, but the process is still running."
    echo "Check the logs at ${data_dir}/grafana.log"
    echo "Recent logs:"
    tail -n 15 ${data_dir}/grafana.log
  '';

  # Redis scripts
  startRedisDetached = pkgs.writeScriptBin "start-redis-detached" ''
    #!${pkgs.bash}/bin/bash
    mkdir -p ${redis_data_dir} ${pid_dir}
    
    echo "Starting Redis on port ${toString redis_port}..."
    nohup ${pkgs.redis}/bin/redis-server ${redisConfig} > ${data_dir}/redis.log 2>&1 &
    PID=$!
    echo $PID > ${pid_dir}/redis.pid
    echo "Redis started with PID $PID. Logs at ${data_dir}/redis.log"
    
    # Wait for Redis to be ready
    echo "Waiting for Redis to initialize..."
    for i in {1..10}; do
      sleep 1
      if ${pkgs.redis}/bin/redis-cli -p ${toString redis_port} ping | grep -q "PONG"; then
        echo "Redis is ready"
        break
      fi
      if [ $i -eq 10 ]; then
        echo "Warning: Redis may not be ready yet"
      else
        echo "Waiting for Redis... ($i/10)"
      fi
    done
  '';

  startRedisClusterDetached = pkgs.writeScriptBin "start-redis-cluster-detached" ''
        #!${pkgs.bash}/bin/bash
        mkdir -p ${redis_data_dir} ${pid_dir}
    
        echo "Starting Redis Cluster with nodes on ports ${builtins.concatStringsSep ", " (map toString redis_cluster_ports)}..."
    
        # Stop any existing cluster instances
        for PORT in ${builtins.concatStringsSep " " redis_cluster_ports}; do
          if pgrep -f "redis-server.*:$PORT" > /dev/null; then
            pkill -f "redis-server.*:$PORT"
            echo "Stopped existing Redis instance on port $PORT"
          fi
        done
    
              # Start Redis instances
        for PORT in ${builtins.concatStringsSep " " redis_cluster_ports}; do
          NODE_DIR="${redis_data_dir}/cluster-$PORT"
          mkdir -p $NODE_DIR
      
          # Create configuration file
          cat > $NODE_DIR/redis.conf << EOF
    port $PORT
    cluster-enabled yes
    cluster-config-file $NODE_DIR/nodes.conf
    cluster-node-timeout 5000
    appendonly yes
    dir $NODE_DIR
    protected-mode no
    bind 0.0.0.0
    EOF
      
          # Start Redis server with this configuration
          nohup ${pkgs.redis}/bin/redis-server $NODE_DIR/redis.conf > ${data_dir}/redis-$PORT.log 2>&1 &
          PID=$!
          echo $PID > ${pid_dir}/redis-$PORT.pid
          echo "Redis node started on port $PORT with PID $PID"
        done
    
        # Wait for all instances to start
        echo "Waiting for Redis nodes to initialize..."
        sleep 5
    
        ALL_RUNNING=true
        for PORT in ${builtins.concatStringsSep " " redis_cluster_ports}; do
          if ! ${pkgs.redis}/bin/redis-cli -p $PORT ping > /dev/null 2>&1; then
            ALL_RUNNING=false
            echo "Warning: Redis node on port $PORT is not responding"
          fi
        done
    
        if [ "$ALL_RUNNING" = false ]; then
          echo "Not all Redis nodes are running. Cluster creation may fail."
        fi
    
        # Redis Cluster configuration
        echo "Initializing Redis Cluster..."
        CLUSTER_HOSTS=""
        for PORT in ${builtins.concatStringsSep " " redis_cluster_ports}; do
          CLUSTER_HOSTS="$CLUSTER_HOSTS 127.0.0.1:$PORT"
        done
    
        # Use redis-cli to create the cluster
        echo "yes" | ${pkgs.redis}/bin/redis-cli --cluster create $CLUSTER_HOSTS --cluster-replicas 1
    
        if [ $? -eq 0 ]; then
          echo "Redis Cluster initialized successfully."
        else
          echo "Failed to initialize Redis Cluster. Check logs for details."
        fi
    
        echo "Redis Cluster is available. Use redis-cli -c -p <port> to connect."
  '';

  debugRedis = pkgs.writeScriptBin "debug-redis" ''
    #!${pkgs.bash}/bin/bash
    
    echo "Redis Debug Info"
    echo "================"
    echo ""
    
    echo "1. Version information:"
    ${pkgs.redis}/bin/redis-server --version
    echo ""
    
    echo "2. Check for running Redis instances:"
    ps aux | grep redis-server
    echo ""
    
    echo "3. Directory permissions:"
    ls -la ${redis_data_dir} 2>/dev/null || echo "No Redis data directory found"
    echo ""
    
    echo "4. Redis log tail:"
    echo "Standalone Redis log:"
    tail -n 30 ${data_dir}/redis.log 2>/dev/null || echo "No standalone Redis log file found"
    echo ""
    
    echo "5. Redis connectivity test:"
    echo "Standalone Redis:"
    ${pkgs.redis}/bin/redis-cli -p ${toString redis_port} ping 2>/dev/null && echo "Redis is responding on port ${toString redis_port}" || echo "Redis is not responding on port ${toString redis_port}"
    echo ""
    
    echo "6. Cluster check:"
    CLUSTER_RUNNING=false
    for PORT in ${builtins.concatStringsSep " " (map toString redis_cluster_ports)}; do
      if ${pkgs.redis}/bin/redis-cli -p $PORT ping > /dev/null 2>&1; then
        CLUSTER_RUNNING=true
        echo "Redis Cluster node is responding on port $PORT"
        
        # Check if it's actually a cluster
        CLUSTER_INFO=$(${pkgs.redis}/bin/redis-cli -p $PORT cluster info 2>/dev/null)
        if echo "$CLUSTER_INFO" | grep -q "cluster_state:ok"; then
          echo "This is a healthy cluster node."
          echo ""
          echo "Cluster nodes:"
          ${pkgs.redis}/bin/redis-cli -p $PORT cluster nodes | head -n 10
          break
        else
          echo "This node is not part of a healthy cluster."
        fi
      fi
    done
    
    if [ "$CLUSTER_RUNNING" = false ]; then
      echo "No Redis Cluster nodes are running."
    fi
    
    echo ""
    echo "7. Start Redis in foreground (CTRL+C to stop):"
    echo "Press ENTER to start Redis in foreground mode for debug or CTRL+C to exit..."
    read
    
    ${pkgs.redis}/bin/redis-server ${redisConfig} --loglevel debug
  '';

  startAllDetached = pkgs.writeScriptBin "start-detached" ''
    #!${pkgs.bash}/bin/bash
    
    # Parse command line arguments
    REDIS_CLUSTER=false
    
    while [[ $# -gt 0 ]]; do
      case "$1" in
        --redis-cluster)
          REDIS_CLUSTER=true
          shift
          ;;
        *)
          echo "Unknown option: $1"
          echo "Usage: start-detached [--redis-cluster]"
          exit 1
          ;;
      esac
    done
    
    # Setup data directories
    mkdir -p "${data_dir}" "${logs_dir}" "${pid_dir}" "${prometheus_data_dir}" "${postgres_data_dir}" "${redis_data_dir}"
    chmod -R 755 "${data_dir}"
   
    # Start PostgreSQL first (since other services might depend on it)
    ${startPostgresDetached}/bin/start-postgres-detached
     
    # Start Redis (either in standalone or cluster mode)
    if [ "$REDIS_CLUSTER" = true ]; then
      echo "Starting Redis in cluster mode..."
      ${startRedisClusterDetached}/bin/start-redis-cluster-detached
    else
      echo "Starting Redis in standalone mode..."
      ${startRedisDetached}/bin/start-redis-detached
    fi
     
    # Start Loki
    ${startLokiDetached}/bin/start-loki-detached
   
    # Wait for Loki to be ready
    echo "Waiting for Loki to initialize..."
    for i in {1..20}; do
      if curl -s http://localhost:${toString loki_port}/ready > /dev/null 2>&1; then
        echo "Loki is ready"
        break
      fi
      if [ $i -eq 20 ]; then
        echo "Warning: Loki may not be ready yet, but continuing with startup"
      else
        echo "Waiting for Loki... ($i/20)"
        sleep 1
      fi
    done
   
    # Start Tempo
    ${startTempoDetached}/bin/start-tempo-detached
   
    # Wait for Tempo to be ready
    echo "Waiting for Tempo to initialize..."
    for i in {1..20}; do
      if curl -s http://localhost:${toString tempo_port}/ready > /dev/null 2>&1; then
        echo "Tempo is ready"
        break
      fi
      if [ $i -eq 20 ]; then
        echo "Warning: Tempo may not be ready yet, but continuing with startup"
      else
        echo "Waiting for Tempo... ($i/20)"
        sleep 1
      fi
    done
   
    # Start Prometheus
    ${startPrometheusDetached}/bin/start-prometheus-detached
   
    # Wait for Prometheus to be ready
    echo "Waiting for Prometheus to initialize..."
    for i in {1..20}; do
      if curl -s http://localhost:${toString prometheus_port}/-/ready > /dev/null 2>&1; then
        echo "Prometheus is ready"
        break
      fi
      if [ $i -eq 20 ]; then
        echo "Warning: Prometheus may not be ready yet, but continuing with startup"
      else
        echo "Waiting for Prometheus... ($i/20)"
        sleep 1
      fi
    done
   
    # Start Grafana
    ${startGrafanaDetached}/bin/start-grafana-detached
   
    # Start Promtail last
    ${startPromtailDetached}/bin/start-promtail-detached
   
    echo ""
    echo "All services have been started in detached mode."
    echo ""
    echo "Service status:"
    pgrep -f "postgres -D" > /dev/null && echo "PostgreSQL: Running ($(cat ${pid_dir}/postgres.pid 2>/dev/null || echo 'unknown'))" || echo "PostgreSQL: Not running"
    
    # Check Redis (different based on mode)
    if [ "$REDIS_CLUSTER" = true ]; then
      CLUSTER_RUNNING=false
      for PORT in ${builtins.concatStringsSep " " (map toString redis_cluster_ports)}; do
        if pgrep -f "redis-server.*:$PORT" > /dev/null; then
          CLUSTER_RUNNING=true
          echo "Redis Cluster: Node on port $PORT is running ($(cat ${pid_dir}/redis-$PORT.pid 2>/dev/null || echo 'unknown'))"
        fi
      done
      if [ "$CLUSTER_RUNNING" = false ]; then
        echo "Redis Cluster: Not running"
      fi
    else
      pgrep -f "redis-server.*:${toString redis_port}" > /dev/null && echo "Redis: Running ($(cat ${pid_dir}/redis.pid 2>/dev/null || echo 'unknown'))" || echo "Redis: Not running"
    fi
    
    pgrep -f loki > /dev/null && echo "Loki: Running ($(cat ${pid_dir}/loki.pid 2>/dev/null || echo 'unknown'))" || echo "Loki: Not running"
    pgrep -f tempo > /dev/null && echo "Tempo: Running ($(cat ${pid_dir}/tempo.pid 2>/dev/null || echo 'unknown'))" || echo "Tempo: Not running"
    pgrep -f prometheus > /dev/null && echo "Prometheus: Running ($(cat ${pid_dir}/prometheus.pid 2>/dev/null || echo 'unknown'))" || echo "Prometheus: Not running"
    pgrep -f promtail > /dev/null && echo "Promtail: Running ($(cat ${pid_dir}/promtail.pid 2>/dev/null || echo 'unknown'))" || echo "Promtail: Not running"
    pgrep -f "grafana server" > /dev/null && echo "Grafana: Running ($(cat ${pid_dir}/grafana.pid 2>/dev/null || echo 'unknown'))" || echo "Grafana: Not running"
    echo ""
    echo "Access services at:"
    echo "  PostgreSQL: localhost:${toString postgres_port} (${postgres_db})"
    if [ "$REDIS_CLUSTER" = true ]; then
      echo "  Redis Cluster: localhost:${builtins.elemAt redis_cluster_ports 0} (and other ports: ${builtins.concatStringsSep ", " (builtins.tail redis_cluster_ports)})"
    else
      echo "  Redis:      localhost:${toString redis_port}"
    fi
    echo "  Grafana:    http://localhost:${toString grafana_port}"
    echo "  Prometheus: http://localhost:${toString prometheus_port}"
    echo "Log files are in: ${data_dir}/"
    echo "Application logs should be directed to: ${logs_dir}/"
    echo "Tempo endpoints for tracing:"
    echo "  OTLP/HTTP: http://localhost:4318"
    echo "  OTLP/gRPC: localhost:4317"
    echo ""
    echo "PostgreSQL connection string:"
    echo "  postgresql://${postgres_user}:${postgres_password}@localhost:${toString postgres_port}/${postgres_db}"
    
    if [ "$REDIS_CLUSTER" = true ]; then
      echo "Redis Cluster connection information:"
      echo "  Connect with: redis-cli -c -p ${builtins.elemAt redis_cluster_ports 0}"
    else
      echo "Redis connection information:"
      echo "  Connect with: redis-cli -p ${toString redis_port}"
    fi
  '';


  # Script to stop all services
  stopAll = pkgs.writeScriptBin "stop-all" ''
      #!${pkgs.bash}/bin/bash
 
       echo "Stopping all services..."
    
    # Stop PostgreSQL
       if [ -f ${pid_dir}/postgres.pid ]; then
         PID=$(cat ${pid_dir}/postgres.pid)
         if kill -0 $PID 2>/dev/null; then
           echo "Stopping PostgreSQL gracefully (PID $PID)..."
           ${pkgs.postgresql}/bin/pg_ctl stop -D ${postgres_data_dir}/data -m fast
           rm ${pid_dir}/postgres.pid
           echo "PostgreSQL stopped"
         else
           echo "PostgreSQL not running (stale PID file)"
           rm ${pid_dir}/postgres.pid
         fi
       else
         POSTGRES_PID=$(pgrep -f "postgres -D" || echo "")
         if [ -n "$POSTGRES_PID" ]; then
           echo "Stopping PostgreSQL gracefully (PID $POSTGRES_PID)..."
           ${pkgs.postgresql}/bin/pg_ctl stop -D ${postgres_data_dir}/data -m fast
           echo "PostgreSQL stopped"
         else
           echo "No PostgreSQL process found"
         fi
       fi

       # Stop Redis (standalone)
       if [ -f ${pid_dir}/redis.pid ]; then
         PID=$(cat ${pid_dir}/redis.pid)
         if kill -0 $PID 2>/dev/null; then
           kill $PID
           echo "Redis stopped (PID $PID)"
         else
           echo "Redis not running (stale PID file)"
           rm ${pid_dir}/redis.pid
         fi
       else
         REDIS_PID=$(pgrep -f "redis-server.*:${toString redis_port}" || echo "")
         if [ -n "$REDIS_PID" ]; then
           kill $REDIS_PID
           echo "Redis stopped (PID $REDIS_PID)"
         else
           echo "No Redis process found on port ${toString redis_port}"
         fi
       fi
       
       # Stop Redis Cluster nodes
       for PORT in ${builtins.concatStringsSep " " redis_cluster_ports}; do
         if [ -f ${pid_dir}/redis-$PORT.pid ]; then
           PID=$(cat ${pid_dir}/redis-$PORT.pid)
           if kill -0 $PID 2>/dev/null; then
             kill $PID
             echo "Redis Cluster node on port $PORT stopped (PID $PID)"
           else
             echo "Redis Cluster node on port $PORT not running (stale PID file)"
             rm ${pid_dir}/redis-$PORT.pid
           fi
         else
           REDIS_PID=$(pgrep -f "redis-server.*:$PORT" || echo "")
           if [ -n "$REDIS_PID" ]; then
             kill $REDIS_PID
             echo "Redis Cluster node on port $PORT stopped (PID $REDIS_PID)"
           fi
         fi
       done    
    
       if [ -f ${pid_dir}/loki.pid ]; then
         PID=$(cat ${pid_dir}/loki.pid)
         if kill -0 $PID 2>/dev/null; then
           kill $PID
           echo "Loki stopped (PID $PID)"
         else
           echo "Loki not running (stale PID file)"
           rm ${pid_dir}/loki.pid
         fi
       else
         LOKI_PID=$(pgrep -f "loki -config.file" || echo "")
         if [ -n "$LOKI_PID" ]; then
           kill $LOKI_PID
           echo "Loki stopped (PID $LOKI_PID)"
         else
           echo "No Loki process found"
         fi
       fi
    
       if [ -f ${pid_dir}/prometheus.pid ]; then
         PID=$(cat ${pid_dir}/prometheus.pid)
         if kill -0 $PID 2>/dev/null; then
           kill $PID
           echo "Prometheus stopped (PID $PID)"
         else
           echo "Prometheus not running (stale PID file)"
           rm ${pid_dir}/prometheus.pid
         fi
       else
         PROMETHEUS_PID=$(pgrep -f "prometheus --config.file" || echo "")
         if [ -n "$PROMETHEUS_PID" ]; then
           kill $PROMETHEUS_PID
           echo "Prometheus stopped (PID $PROMETHEUS_PID)"
         else
           echo "No Prometheus process found"
         fi
       fi
    
        if [ -f ${pid_dir}/promtail.pid ]; then
        PID=$(cat ${pid_dir}/promtail.pid)
        if kill -0 $PID 2>/dev/null; then
          kill $PID
          echo "Promtail stopped (PID $PID)"
        else
          echo "Promtail not running (stale PID file)"
          rm ${pid_dir}/promtail.pid
        fi
      else
        PROMTAIL_PID=$(pgrep -f "promtail -config.file" || echo "")
        if [ -n "$PROMTAIL_PID" ]; then
          kill $PROMTAIL_PID
          echo "Promtail stopped (PID $PROMTAIL_PID)"
        else
          echo "No Promtail process found"
        fi
      fi
    
      if [ -f ${pid_dir}/tempo.pid ]; then
        PID=$(cat ${pid_dir}/tempo.pid)
        if kill -0 $PID 2>/dev/null; then
          kill $PID
          echo "Tempo stopped (PID $PID)"
        else
          echo "Tempo not running (stale PID file)"
          rm ${pid_dir}/tempo.pid
        fi
      else
        TEMPO_PID=$(pgrep -f "tempo -config.file" || echo "")
        if [ -n "$TEMPO_PID" ]; then
          kill $TEMPO_PID
          echo "Tempo stopped (PID $TEMPO_PID)"
        else
          echo "No Tempo process found"
        fi
      fi
    
      if [ -f ${pid_dir}/grafana.pid ]; then
        PID=$(cat ${pid_dir}/grafana.pid)
        if kill -0 $PID 2>/dev/null; then
          kill $PID
          echo "Grafana stopped (PID $PID)"
        else
          echo "Grafana not running (stale PID file)"
          rm ${pid_dir}/grafana.pid
        fi
      else
        GRAFANA_PID=$(pgrep -f "grafana server" || echo "")
        if [ -n "$GRAFANA_PID" ]; then
          kill $GRAFANA_PID
          echo "Grafana stopped (PID $GRAFANA_PID)"
        else
          echo "No Grafana process found"
        fi
      fi
    
      echo "All services stopped"  '';

  # Script to check status of all services
  statusAll = pkgs.writeScriptBin "status-all" ''
    #!${pkgs.bash}/bin/bash
    
    echo "Checking status of logging services..."

    
    # Check PostgreSQL
    POSTGRES_PID=""
    if [ -f ${pid_dir}/postgres.pid ]; then
      POSTGRES_PID=$(cat ${pid_dir}/postgres.pid)
      if kill -0 $POSTGRES_PID 2>/dev/null; then
        echo "PostgreSQL: Running (PID $POSTGRES_PID)"
      else
        echo "PostgreSQL: Not running (stale PID file)"
        POSTGRES_PID=""
      fi
    else
      echo "PostgreSQL: No PID file found"
    fi
    
    if [ -z "$POSTGRES_PID" ]; then
      # Try to find process
      POSTGRES_PID=$(pgrep -f "postgres -D" || echo "")
      if [ -n "$POSTGRES_PID" ]; then
        echo "PostgreSQL: Running (PID $POSTGRES_PID, no PID file)"
      fi
    fi
    
    # Database connection check
    if ${pkgs.postgresql}/bin/pg_isready -h localhost -p ${toString postgres_port} > /dev/null 2>&1; then
      echo "PostgreSQL: Accepting connections on port ${toString postgres_port}"
      
      # Check database and user
      if PGPASSFILE=${data_dir}/pgconfig/.pgpass ${pkgs.postgresql}/bin/psql -h localhost -p ${toString postgres_port} -U ${postgres_user} -d ${postgres_db} -c "SELECT 1" > /dev/null 2>&1; then
        echo "PostgreSQL: User '${postgres_user}' can connect to database '${postgres_db}'"
      else
        echo "PostgreSQL: User '${postgres_user}' cannot connect to database '${postgres_db}'"
      fi
    else
      echo "PostgreSQL: Not accepting connections"
    fi
    
    # Check Redis (standalone)
    REDIS_PID=""
    if [ -f ${pid_dir}/redis.pid ]; then
      REDIS_PID=$(cat ${pid_dir}/redis.pid)
      if kill -0 $REDIS_PID 2>/dev/null; then
        echo "Redis: Running (PID $REDIS_PID)"
      else
        echo "Redis: Not running (stale PID file)"
        REDIS_PID=""
      fi
    else
      echo "Redis: No PID file found"
    fi
    
    if [ -z "$REDIS_PID" ]; then
      # Try to find process
      REDIS_PID=$(pgrep -f "redis-server.*:${toString redis_port}" || echo "")
      if [ -n "$REDIS_PID" ]; then
        echo "Redis: Running (PID $REDIS_PID, no PID file)"
      fi
    fi
    
    # Redis connection check
    if ${pkgs.redis}/bin/redis-cli -p ${toString redis_port} ping > /dev/null 2>&1; then
      echo "Redis: Accepting connections on port ${toString redis_port}"
    else
      echo "Redis: Not accepting connections on port ${toString redis_port}"
    fi
    
    # Check Redis Cluster
    CLUSTER_RUNNING=false
    for PORT in ${builtins.concatStringsSep " " redis_cluster_ports}; do
      if pgrep -f "redis-server.*:$PORT" > /dev/null; then
        echo "Redis Cluster: Node on port $PORT is running"
        CLUSTER_RUNNING=true
      fi
    done
    
    if [ "$CLUSTER_RUNNING" = true ]; then
      # Check if it's a working cluster
      for PORT in ${builtins.concatStringsSep " " (map toString redis_cluster_ports)}; do
        if ${pkgs.redis}/bin/redis-cli -p $PORT cluster info 2>/dev/null | grep -q "cluster_state:ok"; then
          echo "Redis Cluster: Healthy cluster detected"
          break
        fi
      done
    fi
    
    # Check Prometheus
    PROMETHEUS_PID=""
    if [ -f ${pid_dir}/prometheus.pid ]; then
      PROMETHEUS_PID=$(cat ${pid_dir}/prometheus.pid)
      if kill -0 $PROMETHEUS_PID 2>/dev/null; then
        echo "Prometheus: Running (PID $PROMETHEUS_PID)"
      else
        echo "Prometheus: Not running (stale PID file)"
        PROMETHEUS_PID=""
      fi
    else
      echo "Prometheus: No PID file found"
    fi
    
    if [ -z "$PROMETHEUS_PID" ]; then
      # Try to find process
      PROMETHEUS_PID=$(pgrep -f "prometheus --config.file" || echo "")
      if [ -n "$PROMETHEUS_PID" ]; then
        echo "Prometheus: Running (PID $PROMETHEUS_PID, no PID file)"
      fi
    fi
    
    echo ""
    echo "HTTP endpoints:"
    curl -s http://localhost:${toString prometheus_port}/-/ready > /dev/null 2>&1 && echo "Prometheus: Responding at http://localhost:${toString prometheus_port}" || echo "Prometheus: Not responding"
    curl -s http://localhost:${toString loki_port}/ready > /dev/null 2>&1 && echo "Loki API: Responding at http://localhost:${toString loki_port}" || echo "Loki API: Not responding"
    curl -s http://localhost:${toString tempo_port}/ready > /dev/null 2>&1 && echo "Tempo API: Responding at http://localhost:${toString tempo_port}" || echo "Tempo API: Not responding"
    curl -s http://localhost:${toString grafana_port}/api/health > /dev/null 2>&1 && echo "Grafana: Responding at http://localhost:${toString grafana_port}" || echo "Grafana: Not responding"
    curl -s http://localhost:${toString promtail_port}/ready > /dev/null 2>&1 && echo "Promtail: Responding at http://localhost:${toString promtail_port}" || echo "Promtail: Not responding"
    
    # If Grafana is not responding but might be running, show logs
    if [ -n "$GRAFANA_PID" ] && ! curl -s http://localhost:${toString grafana_port}/api/health > /dev/null 2>&1; then
      echo ""
      echo "Grafana process is running but HTTP endpoint is not responding."
      echo "Recent Grafana logs:"
      tail -n 20 ${data_dir}/grafana.log
    fi
  '';

  # Debug util
  debugGrafana = pkgs.writeScriptBin "debug-grafana" ''
    #!${pkgs.bash}/bin/bash
    
    echo "Grafana Debug Info"
    echo "================="
    echo ""
    echo "1. Version information:"
    ${pkgs.grafana}/bin/grafana server -v
    echo ""
    
    echo "2. Check for running Grafana instances:"
    ps aux | grep grafana
    echo ""
    
    echo "3. Directory permissions:"
    ls -la ${data_dir}
    echo "Grafana directories:"
    ls -la ${grafana_data_dir} 2>/dev/null || echo "No Grafana data directory found"
    echo ""
    
    echo "4. Grafana log tail:"
    tail -n 50 ${data_dir}/grafana.log 2>/dev/null || echo "No log file found"
    echo ""
    
    echo "5. Port check:"
    lsof -i :${toString grafana_port} || echo "Port ${toString grafana_port} is not in use"
    echo ""
    
    echo "6. Test Grafana config file:"
    cat ${grafanaConfig}
    echo ""
    
    echo "7. Start Grafana in foreground (CTRL+C to stop):"
    echo "Press ENTER to start Grafana in foreground mode for debug..."
    read
    
    ${pkgs.grafana}/bin/grafana server \
      -config ${grafanaConfig} \
      -homepath ${pkgs.grafana}/share/grafana
  '';

  # Debug util for Tempo
  debugTempo = pkgs.writeScriptBin "debug-tempo" ''
    #!${pkgs.bash}/bin/bash
    
    echo "Tempo Debug Info"
    echo "================"
    echo ""
    echo "1. Version information:"
    ${pkgs.tempo}/bin/tempo -version
    echo ""
    
    echo "2. Check for running Tempo instances:"
    ps aux | grep tempo
    echo ""
    
    echo "3. Directory permissions:"
    ls -la ${data_dir}
    echo "Tempo directories:"
    ls -la ${tempo_data_dir} 2>/dev/null || echo "No Tempo data directory found"
    echo ""
    
    echo "4. Tempo log tail:"
    tail -n 50 ${data_dir}/tempo.log 2>/dev/null || echo "No log file found"
    echo ""
    
    echo "5. Port check:"
    lsof -i :${toString tempo_port} || echo "Port ${toString tempo_port} is not in use"
    echo ""
    
    echo "6. Test Tempo config file:"
    cat ${tempoConfig}
    echo ""
    
    echo "7. Start Tempo in foreground (CTRL+C to stop):"
    echo "Press ENTER to start Tempo in foreground mode for debug..."
    read
    
    ${pkgs.tempo}/bin/tempo -config.file ${tempoConfig}
  '';

  debugPostgres = pkgs.writeScriptBin "debug-postgres" ''
    #!${pkgs.bash}/bin/bash
    
    echo "PostgreSQL Debug Info"
    echo "====================="
    echo ""
    
    echo "1. Check for running PostgreSQL instances:"
    ps aux | grep postgres
    echo ""
    
    echo "2. Version information:"
    ${pkgs.postgresql}/bin/postgres --version
    echo ""
    
    echo "3. Directory permissions:"
    ls -la ${postgres_data_dir} 2>/dev/null || echo "No PostgreSQL data directory found"
    ls -la ${postgres_data_dir}/data 2>/dev/null || echo "No PostgreSQL data/data directory found"
    echo ""
    
    echo "4. PostgreSQL log tail:"
    tail -n 50 ${data_dir}/postgres.log 2>/dev/null || echo "No log file found"
    echo ""
    
    echo "5. Connection status:"
    ${pkgs.postgresql}/bin/pg_isready -h localhost -p ${toString postgres_port} || echo "PostgreSQL is not accepting connections"
    echo ""
    
    echo "6. Database list:"
    PGPASSFILE=${data_dir}/pgconfig/.pgpass ${pkgs.postgresql}/bin/psql -h localhost -p ${toString postgres_port} -U postgres -l 2>/dev/null || echo "Could not list databases"
    echo ""
    
    echo "7. Table list for ${postgres_db}:"
    PGPASSFILE=${data_dir}/pgconfig/.pgpass ${pkgs.postgresql}/bin/psql -h localhost -p ${toString postgres_port} -U ${postgres_user} -d ${postgres_db} -c "\dt" 2>/dev/null || echo "Could not list tables"
    echo ""
    
    echo "8. Configuration:"
    cat ${postgres_data_dir}/data/postgresql.conf 2>/dev/null || echo "Configuration file not found"
  '';

  runGoAppWithLogging = pkgs.writeScriptBin "with-logging" ''
    #!${pkgs.bash}/bin/bash
    if [ $# -eq 0 ]; then
      echo "Usage: with-logging <path-to-your-go-app> [args...]"
      exit 1
    fi
    
    APP_NAME="$1"
    APP_PATH="$2"
    shift 2
    
    # Create a unique log file based on timestamp
    LOG_FILE="${logs_dir}/app_''${APP_NAME}_$(date +%Y%m%d_%H%M%S).log"
    
    echo "Running Go application and logging to $LOG_FILE"
    
    # Run the Go application and redirect output to the log file
    $APP_PATH "$@" 2>&1 | tee "$LOG_FILE"
  '';
  # Add a helper script to generate test traces to Tempo using OTLP
  generateTestTraces = pkgs.writeScriptBin "generate-test-traces" ''
    #!${pkgs.bash}/bin/bash
    
    echo "Generating test traces to Tempo via OTLP/HTTP..."
    
    # Check if curl is available
    if ! command -v curl &> /dev/null; then
        echo "Error: curl is required but not found"
        exit 1
    fi
    
    # Generate a random trace ID (16 bytes, 32 hex chars)
    TRACE_ID=$(od -An -N16 -tx /dev/urandom | tr -d ' ' | tr -d '\n')
    # Generate a random span ID (8 bytes, 16 hex chars)
    SPAN_ID=$(od -An -N8 -tx /dev/urandom | tr -d ' ' | tr -d '\n' | head -c 16)
    # Current time in nanoseconds
    TIMESTAMP=$(date +%s)000000000
    
    echo "Sending trace with ID: $TRACE_ID"
    
    # Send a test trace to Tempo via OTLP HTTP API
    curl -X POST http://localhost:4318/v1/traces -H "Content-Type: application/json" -d '{
      "resourceSpans": [
        {
          "resource": {
            "attributes": [
              {
                "key": "service.name",
                "value": { "stringValue": "test-service" }
              },
              {
                "key": "environment",
                "value": { "stringValue": "test" }
              }
            ]
          },
          "scopeSpans": [
            {
              "scope": {
                "name": "test-app"
              },
              "spans": [
                {
                  "traceId": "'$TRACE_ID'",
                  "spanId": "'$SPAN_ID'",
                  "name": "test-operation",
                  "kind": 1,
                  "startTimeUnixNano": '$TIMESTAMP',
                  "endTimeUnixNano": '$(($TIMESTAMP + 1000000000))',
                  "attributes": [
                    {
                      "key": "test.key",
                      "value": { "stringValue": "test-value" }
                    }
                  ],
                  "status": {
                    "code": 1
                  }
                }
              ]
            }
          ]
        }
      ]
    }'
    
    if [ $? -eq 0 ]; then
      echo "Test trace sent successfully."
      echo "Search for trace ID: $TRACE_ID"
    else
      echo "Failed to send test trace."
    fi
  '';

in
pkgs.mkShell {
  name = "go-observability-env";

  buildInputs = [
    # Go development tools
    pkgs.go
    pkgs.gotools
    pkgs.gopls
    pkgs.go-outline
    pkgs.gopkgs
    (pkgs.writeShellScriptBin "go-update-deps" ''
      ${pkgs.go}/bin/go get -u
      ${pkgs.go}/bin/go mod tidy
    '')

    # Logging, Metrics & Tracing stack
    pkgs.grafana
    pkgs.grafana-loki
    pkgs.promtail
    pkgs.tempo
    pkgs.prometheus
    pkgs.postgresql
    pkgs.redis # Add Redis

    # Add our new PostgreSQL and Redis scripts
    startPostgresDetached
    startRedisDetached
    startRedisClusterDetached
    debugRedis

    # System utilities
    pkgs.lsof
    pkgs.curl

    # Our custom scripts
    startLokiDetached
    startPromtailDetached
    startTempoDetached
    startGrafanaDetached
    startPrometheusDetached
    startAllDetached
    stopAll
    statusAll
    debugGrafana
    debugPostgres
    debugTempo
    runGoAppWithLogging
    generateTestTraces
    resetPostgresDB
  ];

  shellHook = ''
      echo "Go Observability Development Environment"
      echo "========================================"
      echo ""
      echo "Available commands:"
      echo "  start-detached [--redis-cluster] - Start all services in detached mode"
      echo "                                     (Use --redis-cluster flag to start Redis in cluster mode)"
      echo "  status-all               - Check status of all services"
      echo "  stop-all                 - Stop all services"
      echo "  debug-grafana            - Run diagnostics on Grafana"
      echo "  debug-tempo              - Run diagnostics on Tempo"
      echo "  debug-postgres           - Run diagnostics on PostgreSQL"
      echo "  debug-redis              - Run diagnostics on Redis"
      echo "  with-logging <binary>    - Run your Go app with logging to ${logs_dir}/"
      echo "  generate-test-traces     - Send test traces to Tempo"
      echo "  start-postgres-detached  - Start PostgreSQL in detached mode"
      echo ""
      echo "Individual service commands:"
      echo "  start-loki-detached          - Start just Loki in detached mode"
      echo "  start-promtail-detached      - Start just Promtail in detached mode"
      echo "  start-tempo-detached         - Start just Tempo in detached mode"
      echo "  start-grafana-detached       - Start just Grafana in detached mode"
      echo "  start-prometheus-detached    - Start just Prometheus in detached mode"
      echo "  start-redis-detached         - Start just Redis in standalone mode"
      echo "  start-redis-cluster-detached - Start Redis in cluster mode"
      echo ""
      echo "Ports:"
      echo "  Grafana:    http://localhost:${toString grafana_port}"
      echo "  Loki:       http://localhost:${toString loki_port}"
      echo "  Tempo:      http://localhost:${toString tempo_port}"
      echo "  Promtail:   http://localhost:${toString promtail_port}"
      echo "  Prometheus: http://localhost:${toString prometheus_port}"
      echo "  PostgreSQL: localhost:${toString postgres_port}"
      echo "  Redis:      localhost:${toString redis_port}"
      echo "  Redis Cluster: localhost:${toString (builtins.elemAt redis_cluster_ports 0)} (and other ports)"
      echo ""
      echo "PostgreSQL connection info:"
      echo "  Database: ${postgres_db}"
      echo "  User:     ${postgres_user}"
      echo "  Password: ${postgres_password}"
      echo "  URL:      postgresql://${postgres_user}:${postgres_password}@localhost:${toString postgres_port}/${postgres_db}"
      echo ""
      echo "Redis connection info:"
      echo "  Standalone: redis-cli -p ${toString redis_port}"
      echo "  Cluster:    redis-cli -c -p ${builtins.elemAt redis_cluster_ports 0}"
      echo ""
      echo "Tracing Endpoints:"
      echo "  OTLP/HTTP: http://localhost:4318"
      echo "  OTLP/gRPC: localhost:4317"
      echo ""
      echo "Log Directory:"
      echo "  ${logs_dir}/"
      echo ""
    
      # Create required directories
      mkdir -p ${logs_dir} ${pid_dir} ${prometheus_data_dir} ${redis_data_dir}
      chmod -R 755 ${data_dir} 2>/dev/null || true
    # Set PostgreSQL environment variables for this shell
    export PGHOST=localhost
    export PGPORT=${toString postgres_port}
    export PGDATABASE=${postgres_db}
    export PGUSER=${postgres_user}
    
    # Create pgpass file directory
    mkdir -p ${data_dir}/pgconfig
  '';
}
