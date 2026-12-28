<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Model;

final class Walk extends Model
{
    protected $fillable = ['name', 'minutes', 'route'];
}
