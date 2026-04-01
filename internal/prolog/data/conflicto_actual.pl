% Data from the conflict zone
dist(9, 4, 28.32).
dist(9, 1, 1.41).
dist(9, 5, 19.03).
dist(4, 9, 28.32).
dist(4, 1, 28.28).
dist(4, 5, 20.00).
dist(1, 9, 1.41).
dist(1, 4, 28.28).
dist(1, 5, 20.00).
dist(5, 9, 19.03).
dist(5, 4, 20.00).
dist(5, 1, 20.00).

%% Demand for each node
demand(9, 10).
demand(4, 10).
demand(1, 10).
demand(5, 10).

max_capacity(100).

node_list([9,4,1,5]).
