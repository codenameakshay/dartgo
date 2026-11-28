main() {
  var f = () sync* {
    yield* 0;
  };
  f;
}
