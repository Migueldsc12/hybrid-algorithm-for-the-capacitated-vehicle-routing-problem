:- dynamic dist/3.
:- dynamic demand/2.
:- dynamic max_capacity/1.
:- dynamic node_list/1.

% Load data from Prolog files
load_data(File) :-
  retractall(dist(_, _, _)),
  retractall(demand(_, _)),
  retractall(max_capacity(_)),
  retractall(node_list(_)),
  consult(File).


% Calculate the total distance of a route
% Base case: a list with one node has 0 distance.
route_distance([_], 0).
route_distance([A,B | Rest], Total):-
  dist(A, B, D),
  route_distance([B | Rest], SubTotal),
  Total is D + SubTotal.

%Calculate total demand of a route  
sum_demand([], 0).
sum_demand([ID | Rest], Total) :-
  demand(ID, D),
  sum_demand(Rest, SubTotal),
  Total is D + SubTotal.

% Constraint: Check if the route is valid (doesnt exceed capacity)
is_valid_route(Route) :-
  max_capacity(Q),
  sum_demand(Route, CurrentLoad),
  CurrentLoad =< Q.

% Core Optimization
% Generates permutations, filters by capacity, and sorts by distance.

optimize(BestRoute, MinDistance) :-
    node_list(L),
    % Buscamos todas las combinaciones que respeten la capacidad
    findall([R, D], (permutation(L, R), is_valid_route(R), route_distance(R, D)), Results),
    (   Results = [] 
    ->  % SI NO HAY RUTAS VÁLIDAS, devolvemos la lista original para no dar error
        node_list(Original),
        BestRoute = Original, 
        MinDistance = 999999
    ;   % Si hay resultados, elegimos el más corto
        sort(2, @=<, Results, [[BestRoute, MinDistance] | _])
    ).
solve(File, BestRoute) :-
    load_data(File),
    optimize(BestRoute, _).