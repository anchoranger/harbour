-- +goose Up
set local search_path = public;
create extension if not exists postgis;
create extension if not exists postgis_raster;
create extension if not exists fuzzystrmatch;
create extension if not exists postgis_topology;
set local search_path = root;

-- +goose Down
