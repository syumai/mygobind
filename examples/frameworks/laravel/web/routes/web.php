<?php

use App\Http\Controllers\WalkController;
use Illuminate\Support\Facades\Route;

Route::get('/', [WalkController::class, 'index']);
Route::get('/walks/new', [WalkController::class, 'create']);
Route::get('/walks/{id}', [WalkController::class, 'show'])->whereNumber('id');
Route::get('/walks/{id}/edit', [WalkController::class, 'edit'])->whereNumber('id');
Route::post('/walks', [WalkController::class, 'save']);
Route::post('/walks/{id}/update', [WalkController::class, 'save'])->whereNumber('id');
Route::post('/walks/{id}/delete', [WalkController::class, 'destroy'])->whereNumber('id');
