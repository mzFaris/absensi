type t = Csv.t

type error =
  | Empty_csv1
  | Missing_column of { name : string; header : string list }

let error_message = function
  | Empty_csv1 -> "csv1 is empty"
  | Missing_column { name; header } ->
      Printf.sprintf "column %S not found in header: %s" name
        (String.concat "," header)

let header_index ~header_name header : (int, error) result =
  let rec find i = function
    | [] -> Error (Missing_column { name = header_name; header })
    | name :: _ when name = header_name -> Ok i
    | _ :: rest -> find (i + 1) rest
  in
  find 0 header

let field row i =
  match List.nth_opt row i with Some value -> value | None -> ""

(* Return [base]'s header plus the rows whose value in [header_name] does not
   appear in [other]. Row order and duplicates from [base] are preserved. *)
let select_missing ~header_name ~(base : t) ~(other : t) : (t, error) result =
  let ( let* ) = Result.bind in
  match base with
  | [] -> Error Empty_csv1
  | header :: rows -> (
      let* base_index = header_index ~header_name header in
      match other with
      | [] -> Ok (header :: rows)
      | other_header :: other_rows ->
          let* other_index = header_index ~header_name other_header in
          let keys = Hashtbl.create (List.length other_rows) in
          List.iter
            (fun row -> Hashtbl.replace keys (field row other_index) ())
            other_rows;
          let missing =
            List.filter
              (fun row -> not (Hashtbl.mem keys (field row base_index)))
              rows
          in
          Ok (header :: missing))
