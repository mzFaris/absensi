type failure = { exit_code : int; message : string }

let ( let* ) = Result.bind

(* ocaml-csv signals I/O and parse problems with exceptions; convert them to
   [result] at this boundary so the rest of the program stays exception-free. *)
let load_csv path =
  try Ok (Csv.load ~strip:false path) with
  | Sys_error message -> Error { exit_code = 1; message }
  | Csv.Failure (record, field, message) ->
      Error
        {
          exit_code = 2;
          message =
            Printf.sprintf "malformed CSV at record %d, field %d: %s" record
              field message;
        }

let print_csv rows =
  try
    Csv.print rows;
    Ok ()
  with Sys_error message -> Error { exit_code = 1; message }

let run header_name csv1 csv2 =
  let* base = load_csv csv1 in
  let* other = load_csv csv2 in
  let* rows =
    Absensi.Csv_diff.select_missing ~header_name ~base ~other
    |> Result.map_error (fun error ->
        { exit_code = 2; message = Absensi.Csv_diff.error_message error })
  in
  print_csv rows

let report { exit_code; message } =
  prerr_endline ("error: " ^ message);
  exit exit_code

let () =
  match Array.to_list Sys.argv with
  | [ _; header_name; csv1; csv2 ] -> (
      match run header_name csv1 csv2 with
      | Ok () -> ()
      | Error failure -> report failure)
  | _ ->
      prerr_endline "usage: absensi <header_name> <csv1> <csv2>";
      exit 2
