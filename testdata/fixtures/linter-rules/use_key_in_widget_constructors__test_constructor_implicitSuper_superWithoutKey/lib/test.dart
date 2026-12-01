import 'package:flutter/widgets.dart';

abstract class ParentWidget extends StatelessWidget {
  final int? i;
  ParentWidget({this.i});
}

abstract class MyWidget extends ParentWidget {
  MyWidget();
}
