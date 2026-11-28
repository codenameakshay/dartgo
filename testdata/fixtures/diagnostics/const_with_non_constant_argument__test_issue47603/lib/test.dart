class C {
  final void Function() c;
  const C(this.c);
}

void main() {
  const C(() {});
}
