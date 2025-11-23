create table teams (
    name text primary key
);

create table users (
   id text primary key,
   username text not null,
   team_name text not null references teams(name) on delete cascade,
   is_active bool not null
);
