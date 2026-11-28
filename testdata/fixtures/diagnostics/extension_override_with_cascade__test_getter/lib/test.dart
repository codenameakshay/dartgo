extension E on int {
  int get g => 0;
}
f() {
  E(3)..g..g;
}
