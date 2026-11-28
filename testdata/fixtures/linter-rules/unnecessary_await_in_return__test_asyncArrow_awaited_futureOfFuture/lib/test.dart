Future<int> f() async => await future;
final future = Future<Future<int>>.value(Future<int>.value(1));
