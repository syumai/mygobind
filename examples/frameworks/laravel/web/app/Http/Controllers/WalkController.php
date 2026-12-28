<?php

namespace App\Http\Controllers;

use App\Models\Walk;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Schema;
use Illuminate\View\View;

final class WalkController
{
    public function __construct()
    {
        $database = storage_path('walks.sqlite');
        if (!is_file($database)) {
            touch($database);
        }
        config(['database.connections.sqlite.database' => $database]);
        if (!Schema::hasTable('walks')) {
            DB::transaction(function () {
                Schema::create('walks', function (Blueprint $table) {
                    $table->id();
                    $table->string('name');
                    $table->unsignedInteger('minutes');
                    $table->text('route');
                    $table->timestamps();
                });
                foreach ([
                    ['Yanaka', 35, 'Nippori Station → Yanaka Ginza → Nezu Shrine'],
                    ['Kanda', 50, 'Hijiri Bridge → Kanda Myojin → Jimbocho'],
                    ['Sumida', 75, 'Kuramae → Azuma Bridge → Sumida Park'],
                ] as [$name, $minutes, $route]) {
                    Walk::create(compact('name', 'minutes', 'route'));
                }
            });
        }
    }

    public function index(Request $request): View
    {
        $minutes = $request->integer('minutes', 180);
        $walks = Walk::where('minutes', '<=', $minutes)->orderBy('minutes')->get();
        return view('planner', compact('walks', 'minutes') + ['title' => 'Tokyo on foot']);
    }

    public function show(int $id): View
    {
        $walk = Walk::findOrFail($id);
        return view('planner', ['walk' => $walk, 'title' => $walk->name]);
    }

    public function create(): View
    {
        return view('planner', ['walk' => new Walk(['minutes' => 30]), 'editing' => true, 'title' => 'New walk']);
    }

    public function edit(int $id): View
    {
        return view('planner', ['walk' => Walk::findOrFail($id), 'editing' => true, 'title' => 'Edit walk']);
    }

    public function save(Request $request, ?int $id = null): JsonResponse
    {
        abort_unless($request->isJson(), 415);
        $validator = validator($request->all(), [
            'name' => ['required', 'string', 'max:80'],
            'route' => ['required', 'string', 'max:1000'],
            'minutes' => ['required', 'integer', 'between:1,180'],
        ]);
        if ($validator->fails()) {
            return new JsonResponse(['error' => $validator->errors()->first()], 422);
        }
        $walk = $id === null ? new Walk() : Walk::findOrFail($id);
        $walk->fill($validator->validated())->save();
        return new JsonResponse(['path' => '/walks/'.$walk->id]);
    }

    public function destroy(Request $request, int $id): JsonResponse
    {
        abort_unless($request->isJson(), 415);
        Walk::findOrFail($id)->delete();
        return new JsonResponse(['path' => '/']);
    }
}
