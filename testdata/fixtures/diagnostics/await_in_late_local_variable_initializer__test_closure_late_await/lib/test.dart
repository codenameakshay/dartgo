main() {
  var v = () async {
    late var v2 = await 42;
    print(v2);
  };
  print(v);
}
