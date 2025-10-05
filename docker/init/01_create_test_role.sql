DO
$$
BEGIN
   IF NOT EXISTS (
      SELECT FROM pg_catalog.pg_roles WHERE rolname = 'testdb') THEN
      CREATE ROLE testdb WITH LOGIN PASSWORD '1357924680q';
   END IF;
END
$$;

DO
$$
BEGIN
   IF NOT EXISTS (
      SELECT FROM pg_database WHERE datname = 'mydb') THEN
      CREATE DATABASE mydb OWNER testdb;
   END IF;
END
$$;


