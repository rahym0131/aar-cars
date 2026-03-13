CREATE DATABASE cars;

set client_encoding to 'UTF-8';
create extension if not exists "uuid-ossp";

create table brand (
                       "uuid" uuid primary key default uuid_generate_v4(),
                       name VARCHAR(255),
)

create table location (
                       "uuid" uuid primary key default uuid_generate_v4(),
                       name VARCHAR(255)
)
create table year (
                       "uuid" uuid primary key default uuid_generate_v4(),
                       name int not null
)

create table drive (
                      "uuid" uuid primary key default uuid_generate_v4(),
                      name varchar(255)
)

create table model (
                      "uuid" uuid primary key default uuid_generate_v4(),
                      name VARCHAR(255),
                      brand_id uuid,
                      constraint brand_id_fk foreign key(brand_id) references brand(uuid) on update cascade on delete set null
)

create table admin (
                       "uuid" uuid primary key default uuid_generate_v4 (),
                       "username" character varying(200) not null,
                       "password" character varying(100) not null,
                       unique ("username")
);

create table slider (
                        "uuid" uuid primary key default uuid_generate_v4(),
                        image varchar(255)
);


create table car (
                     uuid uuid primary key default uuid_generate_v4(),
                     "brand_id" uuid,
                     "model_id" uuid,
                     year varchar,
                     "class_id" uuid,
                     motor varchar,
                     odometer varchar,
                     "drive_id" uuid,
                     vin_code varchar,
                     price varchar not null,
                     "location_id" uuid,
                     phone_number varchar,
                     change boolean,
                     credit boolean,
                     photos varchar [],
                     damaged_photos varchar [],
                     description varchar,
                     "viewed" int default 0,
                     main_photo varchar,
                     constraint brand_id_fk foreign key(brand_id) references brand(uuid) on update cascade on delete set null,
                     constraint model_id_fk foreign key(model_id) references model(uuid) on update cascade on delete set null,
                     constraint class_id_fk foreign key(class_id) references class(uuid) on update cascade on delete set null,
                     constraint drive_id_fk foreign key(drive_id) references drive(uuid) on update cascade on delete set null,
                     constraint location_id_fk foreign key(location_id) references location(uuid) on update cascade on delete set null,
                     "created_at" timestamp with time zone not null default clock_timestamp()
)

create table class (
    "uuid" uuid primary key default uuid_generate_v4(),
    name varchar(255),
    model_id uuid,
    constraint brand_id_fk foreign key(brand_id) references brand(uuid) on update cascade on delete set null
)
