<script lang="ts" setup>
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import type { Pokemon } from '../models/pokemon'
import TitleH from '@/components/TitleH.vue';
const route = useRoute()
const pokemon = ref<Pokemon | null>(null)
const loading = ref(true)
const error = ref<string | null>(null)

const name = route.params.name as string

onMounted(async () => {
  try {
    loading.value = true
    const res = await fetch(`http://127.0.0.1:8088/api/pokedex/name/${name}`)
    if (!res.ok) throw new Error(`HTTP ${res.status}: ${name} not found`)
    pokemon.value = await res.json()
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Failed to fetch'
    console.error('Fetch error:', err)
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <div class="flex flex-col w-full">
    <div v-if="loading" class="loading">Loading {{ name }}...</div>
    <div v-else-if="error" class="error">{{ error }}</div>
    <div v-else-if="!pokemon" class="not-found">Pokémon not found</div>
    <div v-else class="w-full flex flex-col gap-4 p-4 m-4">
      <TitleH>Pokemon Details</TitleH>
      <RouterLink class="btn btn-primary" to="/">Back to PokeDex</RouterLink>
      <div class="flex flex-row gap-4 justify-between bg-base-300 p-4">
        <div class="flex flex-col gap-2 p-2">
          <h1 class="text-2xl font-bold capitalize">{{ pokemon.name }}</h1>
          <p><strong>ID:</strong> {{ pokemon.id }}</p>
          <div class="flex flex-row gap-2">
            <strong>Type:</strong>
              <div class="badge bg-purple-500 text-white p-2" v-if="pokemon.type1 == 'poison' || pokemon.type2 == 'poison' ">
                Poison
              </div>
              <div class="badge bg-red-500 text-white p-2" v-if="pokemon.type1 == 'fire' || pokemon.type2 == 'fire' ">
                Fire
              </div>
              <div class="badge bg-blue-500 text-white p-2" v-if="pokemon.type1 == 'water' || pokemon.type2 == 'water' ">
                Water
              </div>
              <div class="badge bg-green-500 text-white p-2" v-if="pokemon.type1 == 'grass' || pokemon.type2 == 'grass' ">
                Grass
              </div>
              <div class="badge bg-yellow-500 text-white p-2" v-if="pokemon.type1 == 'electric' || pokemon.type2 == 'electric' ">
                Electric
              </div>
              <div class="badge bg-amber-800 text-white p-2" v-if="pokemon.type1 == 'ground' || pokemon.type2 == 'ground' ">
                Ground
              </div>
              <div class="badge bg-gray-500 text-white p-2" v-if="pokemon.type1 == 'rock' || pokemon.type2 == 'rock' ">
                Rock
              </div>
              <div class="badge bg-pink-500 text-white p-2" v-if="pokemon.type1 == 'fairy' || pokemon.type2 == 'fairy' ">
                Fairy
              </div>
              <div class="badge bg-black text-white p-2" v-if="pokemon.type1 == 'dark' || pokemon.type2 == 'dark' ">
                Dark
              </div>
              <div class="badge bg-stone-500 text-white p-2" v-if="pokemon.type1 == 'steel' || pokemon.type2 == 'steel' ">
                Steel
              </div>
              <div class="badge bg-cyan-500 text-white p-2" v-if="pokemon.type1 == 'ice' || pokemon.type2 == 'ice' ">
                Ice
              </div>
              <div class="badge bg-sky-500 text-white p-2" v-if="pokemon.type1 == 'flying' || pokemon.type2 == 'flying' ">
                Flying
              </div>
              <div class="badge bg-pink-700 text-white p-2" v-if="pokemon.type1 == 'psychic' || pokemon.type2 == 'psychic' ">
                Psychic
              </div>
              <div class="badge bg-green-500 text-white p-2" v-if="pokemon.type1 == 'bug' || pokemon.type2 == 'bug' ">
                Bug
              </div>
              <div class="badge bg-green-400 text-white p-2" v-if="pokemon.type1 == 'ghost' || pokemon.type2 == 'ghost' ">
              Ghost
            </div>
            <div class="badge bg-amber-700 text-white p-2" v-if="pokemon.type1 == 'fighting' || pokemon.type2 == 'fighting' ">
              Fighting
            </div>
            <div class="badge bg-slate-500 text-white p-2" v-if="pokemon.type1 == 'dragon' || pokemon.type2 == 'dragon' ">
              Dragon
            </div>
            <div class="badge bg-neutral-400 text-white p-2" v-if="pokemon.type1 == 'normal' || pokemon.type2 == 'normal' ">
              Normal
            </div>
          </div>
          <p><strong>Total:</strong> {{ pokemon.total }}</p>
          <p><strong>HP:</strong> {{ pokemon.hp }}</p>
          <p><strong>Attack:</strong> {{ pokemon.attack }}</p>
          <p><strong>Defense:</strong> {{ pokemon.defense }}</p>
          <p><strong>Sp. Atk:</strong> {{ pokemon.spatk }}</p>
          <p><strong>Sp. Def:</strong> {{ pokemon.spdef }}</p>
          <p><strong>Speed:</strong> {{ pokemon.speed }}</p>
          <p><strong>Generation:</strong> {{ pokemon.generation }}</p>
          <p><strong>Legendary: </strong>
            <span v-if="pokemon.legendary.toString() == 'true'">Yes</span>
            <span v-else>No</span>
          </p>
        </div>
        <img class="m-4 w-auto h-auto" :src="'/pokemon/'+pokemon.id+'.png'" :alt="pokemon.name" >
    </div>
  </div>
</div>
</template>
