import 'dart:async';

var v = (Future<Future<Future<int>>> f) async => await f;
