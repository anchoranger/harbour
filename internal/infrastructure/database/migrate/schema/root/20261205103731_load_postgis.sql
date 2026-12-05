-- +goose Up
create extension if not exists postgis;
create extension if not exists postgis_raster;
create extension if not exists fuzzystrmatch;
create extension if not exists postgis_topology;

-- +goose Down
