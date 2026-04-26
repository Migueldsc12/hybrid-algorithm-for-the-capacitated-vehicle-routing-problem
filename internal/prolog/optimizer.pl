% ══════════════════════════════════════════════════
%  Optimizador exacto multi-ruta para zonas CVRP
%  - B&B inter-ruta sobre asignaciones (capacidad-pruned)
%  - TSP exacto por slot con memoización (Prev → ... → Next)
%  - Fronteras (PrevBoundary/NextBoundary) FIJAS por slot
%  - Salida multi-ruta: [[ids slot1], [ids slot2], ...]
% ══════════════════════════════════════════════════

:- dynamic dist/3.
:- dynamic slot/6.        % slot(SlotIdx, RouteIdx, PrevID, NextID, Cap, LoadOut)
:- dynamic zone_node/3.   % zone_node(NodeID, OrigSlotIdx, Demand)
:- dynamic all_nodes/1.
:- dynamic all_slots/1.

:- dynamic tsp_memo/4.    % tsp_memo(Prev, Next, SortedSet, Cost-Order)

% ── Logging por stderr (no interfiere con stdout) ──
plog(Fmt, Args) :- format(user_error, Fmt, Args), flush_output(user_error).
plog(Msg)        :- plog(Msg, []).

% ── Carga de datos ──
load_data(File) :-
    retractall(dist(_,_,_)),
    retractall(slot(_,_,_,_,_,_)),
    retractall(zone_node(_,_,_)),
    retractall(all_nodes(_)),
    retractall(all_slots(_)),
    retractall(tsp_memo(_,_,_,_)),
    consult(File).

% ── TSP exacto memoizado ──
% best_tsp(Prev, Next, NodeIDs, Cost, OrderedIDs)
%   Encuentra la permutación óptima de NodeIDs que minimiza
%   dist(Prev, X1) + dist(X1, X2) + ... + dist(Xn, Next).
%   Memoiza por (Prev, Next, msort(NodeIDs)).
best_tsp(Prev, Next, [], Cost, []) :-
    !,
    dist(Prev, Next, Cost).
best_tsp(Prev, Next, Nodes, Cost, Order) :-
    msort(Nodes, Sorted),
    (   tsp_memo(Prev, Next, Sorted, Cost-Order)
    ->  true
    ;   tsp_search(Prev, Nodes, Next, Cost, Order),
        assertz(tsp_memo(Prev, Next, Sorted, Cost-Order))
    ).

tsp_search(Prev, Nodes, Next, BestCost, BestOrder) :-
    findall(C-O, perm_cost(Prev, Nodes, Next, C, O), All),
    All = [_|_],
    min_member(BestCost-BestOrder, All).

% perm_cost(From, RemainingNodes, Target, Cost, OrderedList)
perm_cost(From, [], Target, D, []) :-
    dist(From, Target, D).
perm_cost(From, Nodes, Target, Cost, [N | RestOrder]) :-
    select(N, Nodes, Rest),
    dist(From, N, D),
    perm_cost(N, Rest, Target, RestCost, RestOrder),
    Cost is D + RestCost.

% ── Evaluación de una asignación completa ──
% Recibe Assignment = lista [NodeID-SlotIdx-Demand, ...] y Slots,
% devuelve TotalCost y OrderList = [SlotIdx-OrderedIDs, ...].
evaluate_assignment(Assignment, Slots, TotalCost, OrderList) :-
    eval_slots(Slots, Assignment, 0.0, TotalCost, OrderList).

eval_slots([], _, Acc, Acc, []).
eval_slots([slot(I,_,P,N,_,_) | Rest], Assignment, Acc, Total, [I-Order | RestO]) :-
    collect_ids_for_slot(Assignment, I, IDs),
    best_tsp(P, N, IDs, Cost, Order),
    NewAcc is Acc + Cost,
    eval_slots(Rest, Assignment, NewAcc, Total, RestO).

collect_ids_for_slot([], _, []).
collect_ids_for_slot([N-S-_ | T], S, [N | R]) :-
    !, collect_ids_for_slot(T, S, R).
collect_ids_for_slot([_ | T], S, R) :-
    collect_ids_for_slot(T, S, R).

% ── Asignación inicial (= original) ──
% Convierte la lista de nodos n(N,O,D) en formato Assignment: N-Slot-Demand.
original_assignment([], []).
original_assignment([n(N,O,D) | T], [N-O-D | R]) :-
    original_assignment(T, R).

% ── Búsqueda B&B inter-ruta ──
%
% Para cada nodo, probamos su slot original primero (para encontrar pronto
% una buena cota superior), y luego los demás slots. Capacidad acumulada
% se mantiene en una lista [SlotIdx-Demand, ...].
%
% Política de parada:
%   - Tiempo absoluto: Deadline (en segundos, get_time/1)
%   - Estancamiento: si tras MaxNoImprove evaluaciones consecutivas no se
%     mejora el costo, abandonamos. Esto evita que zonas sin oportunidad
%     real de mejora consuman su timeout completo.
%
% explore_assignments(RemainingNodes, Slots, Assigns, SlotDemands, Deadline)
explore_assignments([], Slots, Assigns, _, Deadline) :-
    get_time(Now),
    Now =< Deadline,
    !,
    nb_getval(no_improve, NI),
    nb_getval(max_no_improve, MaxNI),
    NI < MaxNI,
    evaluate_assignment(Assigns, Slots, Cost, Order),
    nb_getval(best_cost, Best),
    (   Cost < Best - 1.0e-9
    ->  nb_setval(best_cost, Cost),
        nb_setval(best_solution, Order),
        nb_setval(no_improve, 0),
        nb_getval(best_count, K),
        K1 is K + 1,
        nb_setval(best_count, K1),
        plog('  [Prolog] Mejora #~w: ~4f~n', [K1, Cost])
    ;   NI1 is NI + 1,
        nb_setval(no_improve, NI1)
    ).
explore_assignments([], _, _, _, _).

explore_assignments([n(N,O,D) | Rest], Slots, Assigns, Dems, Deadline) :-
    get_time(Now),
    Now =< Deadline,
    nb_getval(no_improve, NI),
    nb_getval(max_no_improve, MaxNI),
    NI < MaxNI,
    candidate_slots(O, Slots, Order),
    member(SlotIdx, Order),
    member(slot(SlotIdx,_,_,_,Cap,LoadOut), Slots),
    update_demand(Dems, SlotIdx, D, NewDems, NewSlotDem),
    LoadOut + NewSlotDem =< Cap,
    explore_assignments(Rest, Slots, [N-SlotIdx-D | Assigns], NewDems, Deadline).

% candidate_slots/3: ordena los slots con el original primero (heurística).
candidate_slots(Orig, Slots, [Orig | Others]) :-
    findall(I, (member(slot(I,_,_,_,_,_), Slots), I \= Orig), Others).

% update_demand(SlotDemands, SlotIdx, AddedDemand, NewSlotDemands, NewDemandForSlot)
update_demand([], S, D, [S-D], D).
update_demand([S-D0 | T], S, D, [S-D1 | T], D1) :-
    !, D1 is D0 + D.
update_demand([H | T], S, D, [H | T1], NewDem) :-
    update_demand(T, S, D, T1, NewDem).

% ── Construcción del output multi-ruta ──
% Recibe Solution = [SlotIdx-OrderedIDs, ...] y devuelve [[ids slot1], [ids slot2], ...]
% en orden de slot index. Garantiza un slot vacío [] si Prolog no asignó
% nodos a algún slot.
build_output(Solution, Slots, Output) :-
    findall(IDs,
            ( member(slot(I,_,_,_,_,_), Slots),
              ( member(I-IDs, Solution) -> true ; IDs = [] )
            ),
            Output).

% ── Punto de entrada ──
solve(File, Output) :-
    load_data(File),
    findall(slot(I,R,P,N,C,L), slot(I,R,P,N,C,L), Slots),
    Slots = [_|_],
    findall(n(N,O,D), zone_node(N,O,D), Nodes),
    length(Nodes, NN),
    length(Slots, KK),
    plog('~n  [Prolog] ══ Zona: ~w nodos en ~w slots ══~n', [NN, KK]),

    % Tiempo límite por zona. 1.5s es un cap conservador: la mayoría de zonas
    % útiles encuentran sus mejoras en los primeros 100ms; el resto del tiempo
    % se gasta verificando que no hay nada mejor. El early-exit por estancamiento
    % cierra antes en zonas localmente óptimas.
    Limit = 1.5,
    get_time(Start),
    Deadline is Start + Limit,

    % Costo inicial = asignación original
    original_assignment(Nodes, OrigAssign),
    evaluate_assignment(OrigAssign, Slots, OrigCost, OrigOrder),
    plog('  [Prolog] Costo inicial (asignación original): ~4f~n', [OrigCost]),

    nb_setval(best_cost, OrigCost),
    nb_setval(best_solution, OrigOrder),
    nb_setval(best_count, 0),
    nb_setval(no_improve, 0),
    % Early-exit: si tras N evaluaciones consecutivas no mejoramos, asumimos
    % que la zona está localmente óptima. 5000 es suficiente para explorar
    % varios "vecindarios" alrededor de la asignación original.
    nb_setval(max_no_improve, 5000),

    % B&B (failure-driven loop)
    (   catch(
            ( explore_assignments(Nodes, Slots, [], [], Deadline),
              fail
            ),
            _, true
        )
    ;   true
    ),

    nb_getval(best_cost, BestCost),
    nb_getval(best_solution, BestSol),
    Improvement is OrigCost - BestCost,
    get_time(End),
    Elapsed is End - Start,
    plog('  [Prolog] Costo final: ~4f (mejora: ~4f en ~3fs)~n',
         [BestCost, Improvement, Elapsed]),

    build_output(BestSol, Slots, Output).
