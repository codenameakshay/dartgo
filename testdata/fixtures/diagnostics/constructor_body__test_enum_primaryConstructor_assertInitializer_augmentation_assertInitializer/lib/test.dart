enum E(int x) {
  v(0);
  this : assert(true);
}
augment enum E {;
  augment E(int x) : assert(true);
}
