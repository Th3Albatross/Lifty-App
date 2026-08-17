import 'package:flutter/material.dart';
import 'playlist.dart';
import '../api.dart';
import '../models/song.dart';

class SearchPage extends StatefulWidget {
  final int userId;

  const SearchPage({
    super.key,
    required this.userId,
  });

  @override
  State<SearchPage> createState() => _SearchPageState();
}

class _SearchPageState extends State<SearchPage> {
  final searchController = TextEditingController();

  static const int limit = 25;

  List<Song> songs = [];

  int currentPage = 0;

  bool loading = false;
  bool hasNextPage = false;

  Future<void> searchSongs({bool resetPage = true}) async {
    if (resetPage) {
      currentPage = 0;
    }

    setState(() {
      loading = true;
    });

    try {
      final result = await querySongs(
        searchController.text,
        limit,
        currentPage,
      );

      if (!mounted) return;

      setState(() {
        songs = result;

        // If we received 25 songs, there might be another page.
        // If we received less than 25, this is the last page.
        hasNextPage = result.length == limit;
      });
    } catch (e) {
      if (!mounted) return;

      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          content: Text(e.toString()),
        ),
      );
    } finally {
      if (mounted) {
        setState(() {
          loading = false;
        });
      }
    }
  }

  void nextPage() {
    if (!hasNextPage || loading) return;

    setState(() {
      currentPage++;
    });

    searchSongs(resetPage: false);
  }

  void previousPage() {
    if (currentPage == 0 || loading) return;

    setState(() {
      currentPage--;
    });

    searchSongs(resetPage: false);
  }

  @override
  void dispose() {
    searchController.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('Search Songs'),
        actions: [
          IconButton(
            icon: const Icon(Icons.library_music),
            tooltip: 'My Playlist',
            onPressed: () {
              Navigator.push(
                context,
                MaterialPageRoute(
                  builder: (context) => PlaylistPage(
                    userId: widget.userId,
                  ),
                ),
              );
            },
          ),
        ],
      ),
      body: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          children: [
            Row(
              children: [
                Expanded(
                  child: TextField(
                    controller: searchController,
                    decoration: const InputDecoration(
                      labelText: 'Song title',
                      border: OutlineInputBorder(),
                    ),
                    onSubmitted: (_) => searchSongs(),
                  ),
                ),

                const SizedBox(width: 8),

                FilledButton(
                  onPressed: loading ? null : searchSongs,
                  child: const Text('Search'),
                ),
              ],
            ),

            const SizedBox(height: 16),

            Expanded(
              child: loading
                  ? const Center(
                      child: CircularProgressIndicator(),
                    )
                  : songs.isEmpty
                      ? const Center(
                          child: Text('No songs found'),
                        )
                      : ListView.builder(
                          itemCount: songs.length,
                          itemBuilder: (context, index) {
                            final song = songs[index];

                            return ListTile(
                              title: Text(song.name),
                              subtitle: Text(song.artist.name),
                              trailing: IconButton(
                                icon: const Icon(Icons.add),
                                tooltip: 'Add to playlist',
                                onPressed: () async {
                                  try {
                                    await playlistAdd(
                                      widget.userId,
                                      song.mbid,
                                    );

                                    if (!mounted) return;

                                    ScaffoldMessenger.of(context)
                                        .showSnackBar(
                                      SnackBar(
                                        content: Text(
                                          '${song.name} added to playlist',
                                        ),
                                      ),
                                    );
                                  } catch (e) {
                                    if (!mounted) return;

                                    ScaffoldMessenger.of(context)
                                        .showSnackBar(
                                      SnackBar(
                                        content: Text(e.toString()),
                                      ),
                                    );
                                  }
                                },
                              ),
                            );
                          },
                        ),
            ),

            const SizedBox(height: 8),

            Row(
              mainAxisAlignment: MainAxisAlignment.center,
              children: [
                FilledButton(
                  onPressed: currentPage > 0 && !loading
                      ? previousPage
                      : null,
                  child: const Text('Previous'),
                ),

                const SizedBox(width: 16),

                Text(
                  'Page ${currentPage + 1}',
                  style: const TextStyle(
                    fontWeight: FontWeight.bold,
                  ),
                ),

                const SizedBox(width: 16),

                FilledButton(
                  onPressed: hasNextPage && !loading
                      ? nextPage
                      : null,
                  child: const Text('Next'),
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}
