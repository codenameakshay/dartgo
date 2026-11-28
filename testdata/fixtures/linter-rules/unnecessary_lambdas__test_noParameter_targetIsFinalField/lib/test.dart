class C {
  final f = 1;
  Function m() {
    return () {
      f.toString();
    };
  }
}
