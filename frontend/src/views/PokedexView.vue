<script lang="ts" setup>
import PokemonCard from '@/components/PokemonCard.vue'
import TitleH from '@/components/TitleH.vue'

import type { Pokemon } from '../models/pokemon'
import { ref, onMounted, computed } from 'vue';

const pokemon = ref<Pokemon[]>([])
const defaultPokemon = ref<Pokemon[]>([])
onMounted(async () => {
  pokemon.value = await fetch('http://127.0.0.1:8088/api/pokedex').then(res => res.json())
  defaultPokemon.value = pokemon.value
})
const search = ref('')
const searchType1 = ref('')
const searchType2 = ref('')
const searchtypes = computed(() => {
  return [searchType1.value, searchType2.value].filter(t => t !== '')
})
function searchPokemon() {
  // search by name or by type
  pokemon.value = defaultPokemon.value.filter(p => {
    const nameMatch = p.name.toLowerCase().includes(search.value.toLowerCase())
    //  filter by type1 then further filter by type2
    const typeMatch = searchtypes.value.every(t => p.type1 === t || p.type2 === t)
    return nameMatch && typeMatch
  })
}
</script>

<template>
  <div>
    <TitleH>Simple Pokédex</TitleH>
    <div class="flex flex-row gap-4">
      <input type="text" placeholder="Search..." class="input input-bordered w-full max-w-xs mb-4" v-model="search" v-on:keyup="searchPokemon" />
      <select class="select select-bordered w-full max-w-xs mb-4" v-model="searchType1" v-on:change="searchPokemon">
        <option value="">All Types</option>
        <option value="poison">Poison</option>
        <option value="fire">Fire</option>
        <option value="water">Water</option>
        <option value="grass">Grass</option>
        <option value="electric">Electric</option>
        <option value="ground">Ground</option>
        <option value="rock">Rock</option>
        <option value="fairy">Fairy</option>
        <option value="dark">Dark</option>
        <option value="bug">Bug</option>
        <option value="normal">Normal</option>
        <option value="flying">Flying</option>
        <option value="fighting">Fighting</option>
        <option value="psychic">Psychic</option>
        <option value="ghost">Ghost</option>
        <option value="ice">Ice</option>
        <option value="dragon">Dragon</option>
        <option value="steel">Steel</option>
      </select>
      <select class="select select-bordered w-full max-w-xs mb-4" v-model="searchType2" v-on:change="searchPokemon">
        <option value="">All Types</option>
        <option value="poison">Poison</option>
        <option value="fire">Fire</option>
        <option value="water">Water</option>
        <option value="grass">Grass</option>
        <option value="electric">Electric</option>
        <option value="ground">Ground</option>
        <option value="rock">Rock</option>
        <option value="fairy">Fairy</option>
        <option value="dark">Dark</option>
        <option value="bug">Bug</option>
        <option value="normal">Normal</option>
        <option value="flying">Flying</option>
        <option value="fighting">Fighting</option>
        <option value="psychic">Psychic</option>
        <option value="ghost">Ghost</option>
        <option value="ice">Ice</option>
        <option value="dragon">Dragon</option>
        <option value="steel">Steel</option>
      </select>
      <button class="btn btn-primary mb-4 ml-2" v-on:click="searchPokemon">Search</button>
    </div>
    <div class="flex flex-row flex-wrap gap-4">
        <!-- <a class="flex flex-col gap-2 btn btn-dash h-50 w-48" :href="'/name/'+p.name" v-for="p in pokemon" :key="p.id">
          <div class="capitalize flex flex-row justify-between gap-2">
            <div>#{{p.id}}</div> <div>-</div> <div>{{ p.name }}</div>
          </div>
          <br />
          <img class="h-32 w-32" :src="'/pokemon/'+p.id+'.png'" :alt="p.name" >
        </a> -->
        <PokemonCard v-for="p in pokemon" :key="p.id" :id="p.id" :name="p.name" :image="p.name" :type1="p.type1" :type2="p.type2" />
    </div>
    <div v-if="pokemon.length == 0" class="p-4 m-4 text-center">No Pokemon found</div>
  </div>
</template>
