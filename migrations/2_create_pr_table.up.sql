create table pull_requests (
    id text primary key,
    name text not null,
    author_id text not null references users (id) on delete cascade,
    status text not null,
    created_at timestamp not null,
    merged_at timestamp
);

create table pr_reviewers (
    pr_id text references pull_requests (id) on delete cascade,
    reviewer_id text references users (id) on delete cascade,
    primary key (pr_id, reviewer_id)
)