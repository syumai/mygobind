<!doctype html>
<html lang="en"><head><meta charset="utf-8">
<title>{{ $title }} · Wayfinder</title>
<style>{!! file_get_contents('/shared/app.css') !!}</style></head>
<body class="walks">
<header><nav><a class="brand" href="/">Wayfinder</a><a id="new" href="/walks/new">+ New walk</a></nav></header>
<main>
@isset($walks)
  <h1>{{ $title }}</h1>
  <section class="stats">
    <div><strong>{{ $walks->count() }}</strong>Walks in view</div>
    <div><strong>{{ $walks->sum('minutes') }}</strong>Total minutes</div>
  </section>
  <nav>
    @foreach ([40, 60, 180] as $limit)
      <a class="button" href="?minutes={{ $limit }}" @if ($minutes === $limit) aria-current="page" @endif>
        {{ $limit === 180 ? 'All walks' : "Up to $limit min" }}
      </a>
    @endforeach
  </nav>
  <div class="list">
    @forelse ($walks as $item)
      <a class="row" href="/walks/{{ $item->id }}">
        <div><b>{{ $item->name }}</b><small>{{ $item->route }}</small></div>
        <strong>{{ $item->minutes }} min →</strong>
      </a>
    @empty
      <p>No walks in this time range.</p>
    @endforelse
  </div>
@else
  <a href="/">← All walks</a>
  @isset($editing)
    <h1>{{ $title }}</h1>
    <form id="editor" method="post" action="{{ $walk->exists ? '/walks/'.$walk->id.'/update' : '/walks' }}">
      <label>Name<input name="name" maxlength="80" required value="{{ $walk->name }}"></label>
      <label>Minutes<input name="minutes" type="number" min="1" max="180" required value="{{ $walk->minutes }}"></label>
      <label>Itinerary<textarea name="route" rows="4" maxlength="1000" required>{{ $walk->route }}</textarea></label>
      <button class="primary" type="submit">Save walk</button>
    </form>
  @else
    <article data-delete="/walks/{{ $walk->id }}/delete">
      <small>WALK #{{ $walk->id }} · {{ $walk->minutes }} min</small>
      <h1>{{ $walk->name }}</h1><p>{{ $walk->route }}</p>
    </article>
    <div class="actions">
      <a id="edit" class="button primary" href="/walks/{{ $walk->id }}/edit">Edit walk</a>
      <a id="print" class="button" href="?native=print">Print itinerary</a>
      <a id="delete" class="button danger" href="?native=delete">Delete</a>
    </div>
  @endisset
@endisset
<p role="alert"></p></main>
<footer>Wayfinder · Laravel + SQLite · Session data resets on quit</footer>
<script>{!! file_get_contents('/shared/app.js') !!}</script>
</body></html>
