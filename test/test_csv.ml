let parse input =
  let channel = Csv.of_string ~strip:false input in
  let rows = Csv.input_all channel in
  Csv.close_in channel;
  rows

let render rows =
  let buffer = Buffer.create 256 in
  let channel = Csv.to_buffer buffer in
  Csv.output_all channel rows;
  Csv.close_out channel;
  Buffer.contents buffer

let check name expected actual =
  if expected <> actual then
    failwith
      (Printf.sprintf "%s:\n  expected: %s\n  actual:   %s" name
         (String.concat " | " (List.map (String.concat ";") expected))
         (String.concat " | " (List.map (String.concat ";") actual)))

let unwrap name = function
  | Ok value -> value
  | Error _ -> failwith (name ^ ": unexpected error")

let check_error name = function
  | Ok _ -> failwith (name ^ ": expected an error")
  | Error _ -> ()

let test_parse () =
  check "quoted comma"
    [ [ "a"; "b" ]; [ "1"; "x,y" ] ]
    (parse "a,b\n1,\"x,y\"\n");
  check "escaped quote"
    [ [ "a"; "b" ]; [ "he said \"hi\""; "z" ] ]
    (parse "a,b\n\"he said \"\"hi\"\"\",z\n");
  check "quoted newline"
    [ [ "a"; "b" ]; [ "line1\nline2"; "x" ] ]
    (parse "a,b\n\"line1\nline2\",x\n");
  check "crlf" [ [ "a"; "b" ]; [ "1"; "2" ] ] (parse "a,b\r\n1,2\r\n");
  check "empty fields"
    [ [ "a"; ""; "c" ]; [ ""; "b"; "" ] ]
    (parse "a,,c\n,b,\n")

let test_render () =
  let input = [ [ "id"; "note" ]; [ "1"; "a,b"; "quoted \"text\"" ] ] in
  check "csv output round trips" input (parse (render input))

let test_select_missing () =
  let base = [ [ "id"; "name" ]; [ "1"; "A" ]; [ "2"; "B" ]; [ "3"; "C" ] ] in
  let other = [ [ "id"; "name" ]; [ "2"; "B" ]; [ "4"; "D" ] ] in
  check "rows only in csv1"
    [ [ "id"; "name" ]; [ "1"; "A" ]; [ "3"; "C" ] ]
    (unwrap "rows only in csv1"
       (Absensi.Csv_diff.select_missing ~header_name:"id" ~base ~other));
  check "duplicates preserved"
    [ [ "id" ]; [ "1" ]; [ "1" ] ]
    (unwrap "duplicates preserved"
       (Absensi.Csv_diff.select_missing ~header_name:"id"
          ~base:[ [ "id" ]; [ "1" ]; [ "1" ] ]
          ~other:[ [ "id" ]; [ "2" ] ]));
  check "empty csv2 means everything is missing" base
    (unwrap "empty csv2"
       (Absensi.Csv_diff.select_missing ~header_name:"id" ~base ~other:[]));
  check_error "missing column"
    (Absensi.Csv_diff.select_missing ~header_name:"nope" ~base ~other);
  match Absensi.Csv_diff.select_missing ~header_name:"nope" ~base ~other with
  | Error (Absensi.Csv_diff.Missing_column _) -> ()
  | Error Absensi.Csv_diff.Empty_csv1 ->
      failwith "missing column: unexpected Empty_csv1"
  | Ok _ -> failwith "missing column: expected an error"

let () =
  test_parse ();
  test_render ();
  test_select_missing ();
  print_endline "all tests passed"
