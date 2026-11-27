void f() {
  for (var i = 0; i < 3; i++) {
    print(i);
  while (true) {
    break;
  }
}

void g() {
  try {
    h();
  } catch (e) {
    k();
  }
}
