-- +goose Up
create type incident_status as enum ('open', 'investigating', 'resolving', 'resolved', 'not_planned');

create type navigation_status as enum ('underway', 'docking', 'anchored', 'moored');

create type policy_action as enum ('allow', 'deny');

create type task_status as enum ('pending', 'ongoing', 'completed', 'incomplete');

create type terminal_type as enum ('cargo', 'passenger');

create type vessel_type as enum ('container', 'tanker', 'breakbulk', 'bulk', 'reefer', 'roro', 'cruise');

create table addresses
(
    id           bigserial
        primary key,
    unit_no      text not null,
    address1     text not null,
    address2     text,
    address3     text,
    city         text not null,
    state        text not null,
    postcode     text not null,
    country_code text not null,
    coordinate   geometry
);

create table companies
(
    id                bigserial
        primary key,
    name              text         not null,
    registration_code text         not null,
    email             varchar(254) not null,
    phone_number      text         not null
);

create table company_addresses
(
    company_id bigint not null
        references companies,
    address_id bigint not null
        references addresses,
    primary key (company_id, address_id)
);

create table container_standardized_sizes
(
    id        bigserial
        primary key,
    width_ft  integer not null,
    length_ft integer not null,
    height_ft integer not null
);

create table containers
(
    id      bigserial
        primary key,
    cin     char(11) not null,
    size_id bigint   not null
        references container_standardized_sizes
);

create table dashboard_components
(
    id          bigserial
        primary key,
    name        text not null,
    description text not null
);

create table ports
(
    id       bigserial
        primary key,
    name     text  not null,
    callsign text  not null,
    area     box2d not null
);

create table anchorages
(
    id                    bigserial
        primary key,
    name                  text   not null,
    identification        text   not null,
    area                  box2d  not null,
    maximum_length_m      integer,
    maximum_draft_depth_m integer,
    port_id               bigint not null
        references ports
);

create table channels
(
    id                    bigserial
        primary key,
    name                  text   not null,
    identification        text   not null,
    area                  box2d  not null,
    maximum_length_m      integer,
    maximum_draft_depth_m integer,
    port_id               bigint not null
        references ports
);

create table shipping_labels
(
    id                  bigserial
        primary key,
    port_id             bigint      not null
        references ports,
    company_id          bigint      not null
        references companies,
    shipping_company_id bigint      not null
        references companies,
    remarks             text,
    created_at          timestamptz not null
);

create table shipping_routes
(
    shipping_label_id bigint  not null
        references shipping_labels,
    order_no          integer not null,
    address_id        bigint  not null
        references addresses,
    callsign          text,
    primary key (shipping_label_id, order_no)
);

create table terminals
(
    id      bigserial
        primary key,
    name    text          not null,
    type    terminal_type not null,
    area    box2d         not null,
    port_id bigint        not null
        references ports
);

create table unit_of_measures
(
    id           bigserial
        primary key,
    abbreviation text not null,
    description  text not null
);

create table cargos
(
    id                 bigserial
        primary key,
    name               text    not null,
    description        text    not null,
    quantity           decimal not null,
    unit_of_measure_id bigint  not null
        references unit_of_measures,
    unit_height_m      decimal not null,
    unit_width_m       decimal not null,
    unit_length_m      decimal not null
);

create table container_cargos
(
    container_id bigint not null
        references containers,
    cargo_id     bigint not null
        references cargos,
    primary key (container_id, cargo_id)
);

create table shipping_list_items
(
    id                bigint
        primary key,
    shipping_label_id bigint not null
        references shipping_labels,
    cargo_id          bigint not null
        references cargos,
    remarks           text,
    unique (shipping_label_id, cargo_id)
);

create table unit_of_measure_conversions
(
    id              bigserial
        primary key,
    convert_from_id bigint  not null
        references unit_of_measures,
    convert_into_id bigint  not null
        references unit_of_measures,
    factor          decimal not null
        check (factor > 0),
    unique (convert_from_id, convert_into_id)
);

create table users
(
    id                  bigserial
        primary key,
    username            text                                  not null
        unique,
    email               varchar(254)
        unique,
    display_name        varchar(50),
    phone_number        text
        unique,
    hashed_password     text,
    two_factor_required boolean     default FALSE             not null,
    jwt_version         integer     default 0                 not null,
    created_at          timestamptz default CURRENT_TIMESTAMP not null
);

create table authenticator_apps
(
    id      bigserial
        primary key,
    user_id bigint not null
        unique
        references users,
    name    text   not null,
    secret  text   not null
);

create table backup_codes
(
    id      bigserial
        primary key,
    user_id bigint not null
        references users,
    code    text   not null,
    unique (user_id, code)
);

create table dashboard
(
    id         bigserial
        primary key,
    name       text   not null,
    port_id    bigint not null
        references ports,
    created_by bigint not null
        references users
);

create table dashboard_layouts
(
    id           bigserial
        primary key,
    dashboard_id bigint      not null
        references dashboard,
    component    varchar(50) not null,
    title        text        not null,
    data         json        not null
);

create table email_codes
(
    id      bigserial
        primary key,
    user_id bigint not null
        unique
        references users
);

create table email_passwords
(
    id      bigserial
        primary key,
    user_id bigint not null
        unique
        references users
);

create table files
(
    id          bigserial
        primary key,
    filename    text    not null,
    url         text    not null,
    size_kb     integer not null,
    mimetype    text    not null,
    uploader_id bigint  not null
        references users
);

create table company_profile_images
(
    company_id bigint not null
        references companies,
    file_id    bigint not null
        references files,
    primary key (company_id, file_id)
);

create table notifications
(
    id         bigserial
        primary key,
    title      text                                  not null,
    content    text                                  not null,
    created_by bigint                                not null
        references users,
    created_at timestamptz default CURRENT_TIMESTAMP not null
);

create table notification_dispatches
(
    notification_id bigint                                not null
        references notifications,
    user_id         bigint                                not null
        references users,
    is_important    boolean     default FALSE             not null,
    sent_at         timestamptz default CURRENT_TIMESTAMP not null,
    read_at         timestamptz,
    primary key (notification_id, user_id)
);

create table port_default_dashboard_preferences
(
    port_id      bigint not null
        references ports,
    dashboard_id bigint not null
        references dashboard,
    primary key (port_id, dashboard_id)
);

create table roles
(
    id         bigserial
        primary key,
    name       text   not null,
    remarks    text,
    created_by bigint not null
        references users
);

create table roles_policies
(
    role_id    bigint                                not null
        references roles,
    resource   varchar(50)                           not null,
    action     policy_action                         not null,
    created_by bigint                                not null
        references users,
    created_at timestamptz default CURRENT_TIMESTAMP not null,
    primary key (role_id, resource)
);

create table shipping_list_item_images
(
    shipping_list_item_id bigint not null
        references shipping_list_items,
    file_id               bigint not null
        references files,
    remarks               text,
    primary key (shipping_list_item_id, file_id)
);

create table sms_codes
(
    id      bigserial
        primary key,
    user_id bigint not null
        unique
        references users
);

create table tasks
(
    id          bigserial
        primary key,
    user_id     bigint                                not null
        references users,
    port_id     bigint                                not null
        references ports,
    name        text                                  not null,
    description text                                  not null,
    start_at    timestamptz,
    end_at      timestamptz                           not null,
    created_by  bigint                                not null
        references users,
    created_at  timestamptz default CURRENT_TIMESTAMP not null
);

create table task_logs
(
    id          bigserial
        primary key,
    task_id     bigint                                not null
        references tasks,
    status      task_status                           not null,
    description text                                  not null,
    remarks     text,
    created_by  bigint                                not null
        references users,
    created_at  timestamptz default CURRENT_TIMESTAMP not null
);

create table temporary_one_time_codes
(
    id        bigserial
        primary key,
    user_id   bigint      not null
        references users,
    code      text        not null,
    expire_at timestamptz not null,
    used      boolean default FALSE
);

create table user_dashboard_preferences
(
    user_id      bigint not null
        references users,
    dashboard_id bigint not null
        references dashboard,
    primary key (user_id, dashboard_id)
);

create table username_passwords
(
    id      bigserial
        primary key,
    user_id bigint not null
        unique
        references users
);

create table vessels
(
    id               bigserial
        primary key,
    name             text        not null,
    type             vessel_type not null,
    imo              text,
    mmsi             char(9),
    callsign         text,
    dwt              integer     not null,
    owner_company_id bigint
        references companies
);

create table onloading_labels
(
    shipping_label_id bigint      not null
        primary key
        references shipping_labels,
    vessel_id         bigint      not null
        references vessels,
    remarks           text,
    created_at        timestamptz not null
);

create table onloading_list_items
(
    id                 bigserial
        primary key,
    onloading_label_id bigint not null
        references onloading_labels,
    cargo_id           bigint not null
        references cargos,
    remarks            text,
    unique (onloading_label_id, cargo_id)
);

create table onloading_list_item_images
(
    onloading_list_item_id bigint not null
        references onloading_list_items,
    file_id                bigint not null
        references files,
    remarks                text,
    primary key (onloading_list_item_id, file_id)
);

create table unloading_labels
(
    shipping_label_id bigint      not null
        primary key
        references shipping_labels,
    vessel_id         bigint      not null
        references vessels,
    remarks           text,
    created_at        timestamptz not null
);

create table unloading_list_items
(
    id                 bigserial
        primary key,
    unloading_label_id bigint not null
        references unloading_labels,
    cargo_id           bigint not null
        references cargos,
    remarks            text,
    unique (unloading_label_id, cargo_id)
);

create table unloading_list_item_images
(
    unloading_list_item_id bigint not null
        references unloading_list_items,
    file_id                bigint not null
        references files,
    remarks                text,
    primary key (unloading_list_item_id, file_id)
);

create table vessel_containers
(
    vessel_id    bigint not null
        references vessels,
    container_id bigint not null
        references containers,
    primary key (vessel_id, container_id)
);

create table wharfs
(
    id             bigserial
        primary key,
    name           text   not null,
    identification text   not null,
    area           box2d  not null,
    terminal_id    bigint not null
        references terminals
);

create table berths
(
    id             bigserial
        primary key,
    name           text    not null,
    identification text    not null,
    area           box2d   not null,
    maximum_dwt    integer not null,
    wharf_id       bigint  not null
        references wharfs
);

create table berth_supported_vessel_types
(
    berth_id    bigint      not null
        references berths,
    vessel_type vessel_type not null,
    primary key (berth_id, vessel_type)
);

create table container_yards
(
    id       bigserial
        primary key,
    name     text   not null,
    area     box2d  not null,
    wharf_id bigint not null
        references wharfs
);

create table container_yard_containers
(
    container_yard_id bigint                                not null
        references container_yards,
    container_id      bigint                                not null
        references containers,
    entered_at        timestamptz default CURRENT_TIMESTAMP not null,
    primary key (container_yard_id, container_id)
);

create table incidents
(
    id          bigserial
        primary key,
    description text                                  not null,
    berth_id    bigint
        references berths,
    wharf_id    bigint
        references wharfs,
    terminal_id bigint
        references terminals,
    port_id     bigint                                not null
        references ports,
    created_by  bigint                                not null
        references users,
    created_at  timestamptz default CURRENT_TIMESTAMP not null
);

create table incident_logs
(
    id          bigserial
        primary key,
    incident_id bigint                                not null
        references incidents,
    status      incident_status                       not null,
    description text                                  not null,
    remarks     text,
    created_by  bigint                                not null
        references users,
    created_at  timestamptz default CURRENT_TIMESTAMP not null
);

create table incident_log_images
(
    incident_log_id bigint not null
        references incident_logs,
    file_id         bigint not null
        references files,
    remarks         text,
    primary key (incident_log_id, file_id)
);

create table liquid_tanks
(
    id               bigserial
        primary key,
    name             text    not null,
    area             box2d   not null,
    maximum_volume_l integer not null,
    wharf_id         bigint  not null
        references wharfs
);

create table vessel_navigation_status
(
    vessel_id    bigint
        primary key
        references vessels,
    coordinate   geometry          not null,
    status       navigation_status not null,
    anchorage_id bigint
        references anchorages,
    channel_id   bigint
        references channels,
    berth_id     bigint
        references berths,
    check ((anchorage_id IS NOT NULL)::integer +
           (channel_id IS NOT NULL)::integer +
           (berth_id IS NOT NULL)::integer <= 1)
);

create table warehouses
(
    id       bigserial
        primary key,
    name     text   not null,
    area     box2d  not null,
    wharf_id bigint not null
        references wharfs
);

create table warehouse_cargos
(
    warehouse_id bigint                                not null
        references warehouses,
    cargo_id     bigint                                not null
        references cargos,
    entered_at   timestamptz default CURRENT_TIMESTAMP not null,
    primary key (warehouse_id, cargo_id)
);

-- +goose Down
drop type incident_status cascade;

drop type navigation_status cascade;

drop type policy_action cascade;

drop type task_status cascade;

drop type terminal_type cascade;

drop type vessel_type cascade;

drop table authenticator_apps cascade;

drop table backup_codes cascade;

drop table berth_supported_vessel_types cascade;

drop table company_addresses cascade;

drop table company_profile_images cascade;

drop table container_cargos cascade;

drop table container_yard_containers cascade;

drop table container_yards cascade;

drop table dashboard_layouts cascade;

drop table email_codes cascade;

drop table email_passwords cascade;

drop table incident_log_images cascade;

drop table incident_logs cascade;

drop table incidents cascade;

drop table liquid_tanks cascade;

drop table notification_dispatches cascade;

drop table notifications cascade;

drop table onloading_list_item_images cascade;

drop table onloading_list_items cascade;

drop table onloading_labels cascade;

drop table port_default_dashboard_preferences cascade;

drop table roles_policies cascade;

drop table roles cascade;

drop table shipping_list_item_images cascade;

drop table shipping_list_items cascade;

drop table shipping_routes cascade;

drop table addresses cascade;

drop table sms_codes cascade;

drop table task_logs cascade;

drop table tasks cascade;

drop table temporary_one_time_codes cascade;

drop table unit_of_measure_conversions cascade;

drop table unloading_list_item_images cascade;

drop table files cascade;

drop table unloading_list_items cascade;

drop table unloading_labels cascade;

drop table shipping_labels cascade;

drop table user_dashboard_preferences cascade;

drop table dashboard cascade;

drop table username_passwords cascade;

drop table users cascade;

drop table vessel_containers cascade;

drop table containers cascade;

drop table container_standardized_sizes cascade;

drop table vessel_navigation_status cascade;

drop table anchorages cascade;

drop table berths cascade;

drop table channels cascade;

drop table vessels cascade;

drop table companies cascade;

drop table warehouse_cargos cascade;

drop table cargos cascade;

drop table unit_of_measures cascade;

drop table warehouses cascade;

drop table wharfs cascade;

drop table terminals cascade;

drop table ports cascade;
