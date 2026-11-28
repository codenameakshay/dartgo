class C {
  get f => 2;

  Function m() {
    return () {
      f.toString();
    };
  }
}
