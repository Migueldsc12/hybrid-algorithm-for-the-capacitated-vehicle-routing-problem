:- dynamic dist/3.
:- dynamic demand/2.
:- dynamic max_capacity/1.
:- dynamic node_list/1.

% ══════════════════════════════════════════════════
%  Optimizador de zonas de conflicto para CVRP
%  Usa Multi-start NN + 2-opt + Or-opt
% ══════════════════════════════════════════════════

% ── Utilidad de logging (escribe a stderr para no interferir con stdout) ──
log(Fmt, Args) :- format(user_error, Fmt, Args), flush_output(user_error).
log(Msg)        :- log(Msg, []).

% ── Carga de datos ──
load_data(File) :-
    log('  [Prolog] Cargando datos: ~w~n', [File]),
    retractall(dist(_, _, _)),
    retractall(demand(_, _)),
    retractall(max_capacity(_)),
    retractall(node_list(_)),
    consult(File),
    node_list(Nodes),
    length(Nodes, N),
    log('  [Prolog] Datos cargados: ~w nodos~n', [N]).

% ── Cálculo de costo de una ruta ──
route_cost([_], 0) :- !.
route_cost([A, B | Rest], Total) :-
    dist(A, B, D),
    route_cost([B | Rest], Sub),
    Total is D + Sub.

% ── Nearest-Neighbour heurístico ──
% Construye una ruta visitando siempre el nodo más cercano disponible.

nn_route(Nodes, Route, Cost) :-
    Nodes = [Start | _],
    select(Start, Nodes, Remaining),
    nn_build(Start, Remaining, [Start], RevRoute, 0, Cost),
    reverse(RevRoute, Route).

nn_build(_, [], Acc, Acc, Cost, Cost) :- !.
nn_build(Current, Remaining, Acc, Route, CostAcc, TotalCost) :-
    find_nearest(Current, Remaining, Nearest, D),
    select(Nearest, Remaining, Rest),
    NewCost is CostAcc + D,
    nn_build(Nearest, Rest, [Nearest | Acc], Route, NewCost, TotalCost).

find_nearest(Current, [H | T], Nearest, MinDist) :-
    dist(Current, H, D0),
    find_nearest_acc(Current, T, H, D0, Nearest, MinDist).

find_nearest_acc(_, [], Best, BestD, Best, BestD) :- !.
find_nearest_acc(Current, [H | T], CurBest, CurBestD, Nearest, MinDist) :-
    dist(Current, H, D),
    (   D < CurBestD
    ->  find_nearest_acc(Current, T, H, D, Nearest, MinDist)
    ;   find_nearest_acc(Current, T, CurBest, CurBestD, Nearest, MinDist)
    ).

% ── Multi-start NN ──
% Prueba iniciar desde cada nodo y retorna la mejor ruta encontrada.

multi_nn(Nodes, BestRoute, BestCost) :-
    length(Nodes, N),
    log('  [Prolog] Multi-start NN: probando ~w puntos de inicio...~n', [N]),
    findall(
        Cost-Route,
        (   member(Start, Nodes),
            select(Start, Nodes, Others),
            nn_build(Start, Others, [Start], RevR, 0, Cost),
            reverse(RevR, Route)
        ),
        Results
    ),
    length(Results, NumResults),
    msort(Results, [BestCost-BestRoute | _]),
    log('  [Prolog] Multi-start NN: ~w rutas evaluadas, mejor costo = ~2f~n', [NumResults, BestCost]).

% ── 2-opt local ──
% Mejora iterativamente la ruta invirtiendo segmentos que reducen el costo.

two_opt_improve(Route, BestRoute, BestCost) :-
    route_cost(Route, InitCost),
    log('  [Prolog] 2-opt: costo inicial = ~2f~n', [InitCost]),
    two_opt_loop(Route, InitCost, BestRoute, BestCost, 0).

two_opt_loop(Route, Cost, BestRoute, BestCost, Iter) :-
    (   two_opt_step(Route, Cost, NewRoute, NewCost)
    ->  NextIter is Iter + 1,
        log('  [Prolog] 2-opt iteración ~w: ~2f → ~2f~n', [NextIter, Cost, NewCost]),
        two_opt_loop(NewRoute, NewCost, BestRoute, BestCost, NextIter)
    ;   BestRoute = Route,
        BestCost = Cost,
        log('  [Prolog] 2-opt: convergió tras ~w iteraciones, costo final = ~2f~n', [Iter, Cost])
    ).

% Busca el primer swap 2-opt que mejore el costo. First-improvement.
two_opt_step(Route, Cost, NewRoute, NewCost) :-
    length(Route, Len),
    Len >= 4,
    MaxI is Len - 2,
    between(1, MaxI, I),
    I1 is I + 1,
    MaxJ is Len - 1,
    between(I1, MaxJ, J),
    two_opt_swap(Route, I, J, Candidate),
    route_cost(Candidate, CandCost),
    CandCost < Cost - 0.001,  % Umbral para evitar ciclos por punto flotante
    !,
    NewRoute = Candidate,
    NewCost = CandCost.

% Invierte el segmento [I, J] de la ruta (0-indexed).
two_opt_swap(Route, I, J, NewRoute) :-
    length(Prefix, I),
    append(Prefix, Rest, Route),
    SegLen is J - I + 1,
    length(Seg, SegLen),
    append(Seg, Suffix, Rest),
    reverse(Seg, RevSeg),
    append(Prefix, RevSeg, Temp),
    append(Temp, Suffix, NewRoute).

% ── Or-opt local ──
% Mueve segmentos de 1, 2 o 3 nodos a mejor posición.

or_opt_improve(Route, BestRoute, BestCost) :-
    route_cost(Route, InitCost),
    log('  [Prolog] Or-opt: costo inicial = ~2f~n', [InitCost]),
    or_opt_loop(Route, InitCost, BestRoute, BestCost, 0).

or_opt_loop(Route, Cost, BestRoute, BestCost, Iter) :-
    (   or_opt_step(Route, Cost, NewRoute, NewCost)
    ->  NextIter is Iter + 1,
        log('  [Prolog] Or-opt iteración ~w: ~2f → ~2f~n', [NextIter, Cost, NewCost]),
        or_opt_loop(NewRoute, NewCost, BestRoute, BestCost, NextIter)
    ;   BestRoute = Route,
        BestCost = Cost,
        log('  [Prolog] Or-opt: convergió tras ~w iteraciones, costo final = ~2f~n', [Iter, Cost])
    ).

or_opt_step(Route, Cost, NewRoute, NewCost) :-
    length(Route, Len),
    Len >= 4,
    member(SegSize, [1, 2, 3]),
    MaxI is Len - SegSize,
    between(1, MaxI, I),
    % Extraer segmento
    length(Prefix, I),
    append(Prefix, Rest, Route),
    length(Seg, SegSize),
    append(Seg, Suffix, Rest),
    append(Prefix, Suffix, WithoutSeg),
    % Reinsertar en otra posición
    length(WithoutSeg, WLen),
    MaxJ is WLen - 1,
    between(1, MaxJ, J),
    J \= I,
    length(Pre2, J),
    append(Pre2, Suf2, WithoutSeg),
    append(Pre2, Seg, Temp),
    append(Temp, Suf2, Candidate),
    route_cost(Candidate, CandCost),
    CandCost < Cost - 0.001,
    !,
    NewRoute = Candidate,
    NewCost = CandCost.

% ── Pipeline completo de optimización ──
% Multi-start NN → 2-opt → or-opt
optimize_zone(BestRoute, BestCost) :-
    log('  [Prolog] ══ Iniciando pipeline de optimización ══~n'),
    multi_nn_route(NNRoute, NNCost),
    log('  [Prolog] ── Fase 1 completada (NN): costo = ~2f ──~n', [NNCost]),
    two_opt_improve(NNRoute, Route2, TwoOptCost),
    log('  [Prolog] ── Fase 2 completada (2-opt): costo = ~2f ──~n', [TwoOptCost]),
    or_opt_improve(Route2, BestRoute, BestCost),
    log('  [Prolog] ── Fase 3 completada (Or-opt): costo = ~2f ──~n', [BestCost]),
    Improvement is NNCost - BestCost,
    log('  [Prolog] ══ Pipeline finalizado: ~2f → ~2f (mejora: ~2f) ══~n', [NNCost, BestCost, Improvement]).

multi_nn_route(BestRoute, BestCost) :-
    node_list(Nodes),
    multi_nn(Nodes, BestRoute, BestCost).

% ── Punto de entrada ──
solve(File, BestRoute) :-
    load_data(File),
    optimize_zone(BestRoute, _),
    log('  [Prolog] Solución encontrada: ~w~n', [BestRoute]).