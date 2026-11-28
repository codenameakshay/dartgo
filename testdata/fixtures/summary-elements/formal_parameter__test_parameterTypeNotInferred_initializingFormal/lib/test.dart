class C {
  var x;
  C.positional([this.x = 1]);
  C.named({this.x: 1});
}
