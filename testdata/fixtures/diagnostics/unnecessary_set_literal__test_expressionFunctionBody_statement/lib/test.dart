void g(void Function(bool) fun) {}

void f() {
  g((value) => {if (value) print('')});
}
