extension E on String {
  int get g => 0;
}

void f() {}

void h() {
  E(f()).g;
}
