import 'package:flutter_test/flutter_test.dart';
import 'package:gopeed/api/model/task.dart';
import 'package:gopeed/api/model/task_stats.dart';

void main() {
  test('HTTP stats parse the current Go connection payload', () {
    final stats =
        TaskStats.fromJson(Protocol.http, {
              'snapshot': {
                'connections': [
                  {'downloaded': 1024, 'total': 4096, 'completed': false, 'failed': false, 'retryTimes': 2},
                  {'downloaded': 2048, 'total': 2048, 'completed': true, 'failed': false, 'retryTimes': 0},
                ],
              },
              'runtime': null,
            })
            as HttpTaskStats;

    expect(stats.connections, hasLength(2));
    expect(stats.connections.first.downloaded, 1024);
    expect(stats.connections.first.total, 4096);
    expect(stats.connections.first.retryTimes, 2);
    expect(stats.connections.last.completed, isTrue);
  });

  test('FTP stats use the HTTP connection layout', () {
    final stats =
        TaskStats.fromJson(Protocol.ftp, {
              'snapshot': {
                'connections': [
                  {'downloaded': 512, 'total': 1024, 'completed': false, 'failed': false, 'retryTimes': 1},
                ],
              },
              'runtime': null,
            })
            as HttpTaskStats;

    expect(stats.connections.single.downloaded, 512);
    expect(stats.connections.single.retryTimes, 1);
  });

  test('piece map rejects unsupported versions and malformed byte lengths', () {
    expect(
      TaskPieceMap.fromJson({
        'encoding': 'bitset-v2',
        'pieceCount': 4,
        'pieceSize': 1024,
        'completedPieces': 0,
        'data': 'AA==',
      }),
      isNull,
    );
    expect(
      TaskPieceMap.fromJson({
        'encoding': 'bitset-v1',
        'pieceCount': 9,
        'pieceSize': 1024,
        'completedPieces': 0,
        'data': 'AA==',
      }),
      isNull,
    );
  });

  test('ED2K stats parse the existing aggregate fields', () {
    final stats =
        TaskStats.fromJson(Protocol.ed2k, {
              'snapshot': {'upload': 320, 'totalDone': 68, 'totalWanted': 100},
              'runtime': {'activePeers': 12, 'totalPeers': 86, 'downloadRate': 4800000, 'uploadRate': 320000},
            })
            as Ed2kTaskStats;

    expect(stats.totalPeers, 86);
    expect(stats.downloadRate, 4800000);
    expect(stats.totalDone / stats.totalWanted, 0.68);
    expect(stats.peers, isEmpty);
  });

  test('a missing protocol has no statistics panel', () {
    expect(
      TaskStats.fromJson(null, {
        'snapshot': {'value': 1},
      }),
      isNull,
    );
  });
}
