<script setup lang="ts">
const props = defineProps<{
  type1: string;
  type2: string | null;
}>();

</script>


<template>
  <div class="flex flex-row gap-2 justify-center">
    <div class="badge bg-purple-500 text-white p-2" v-if="props.type1 == 'poison' || props.type2 == 'poison' ">
      Poison
    </div>
    <div class="badge bg-red-500 text-white p-2" v-if="props.type1 == 'fire' || props.type2 == 'fire' ">
      Fire
    </div>
    <div class="badge bg-blue-500 text-white p-2" v-if="props.type1 == 'water' || props.type2 == 'water' ">
      Water
    </div>
    <div class="badge bg-green-500 text-white p-2" v-if="props.type1 == 'grass' || props.type2 == 'grass' ">
      Grass
    </div>
    <div class="badge bg-yellow-500 text-white p-2" v-if="props.type1 == 'electric' || props.type2 == 'electric' ">
      Electric
    </div>
    <div class="badge bg-amber-800 text-white p-2" v-if="props.type1 == 'ground' || props.type2 == 'ground' ">
      Ground
    </div>
    <div class="badge bg-gray-500 text-white p-2" v-if="props.type1 == 'rock' || props.type2 == 'rock' ">
      Rock
    </div>
    <div class="badge bg-pink-500 text-white p-2" v-if="props.type1 == 'fairy' || props.type2 == 'fairy' ">
      Fairy
    </div>
    <div class="badge bg-black text-white p-2" v-if="props.type1 == 'dark' || props.type2 == 'dark' ">
      Dark
    </div>
    <div class="badge bg-stone-500 text-white p-2" v-if="props.type1 == 'steel' || props.type2 == 'steel' ">
      Steel
    </div>
    <div class="badge bg-cyan-500 text-white p-2" v-if="props.type1 == 'ice' || props.type2 == 'ice' ">
      Ice
    </div>
    <div class="badge bg-sky-500 text-white p-2" v-if="props.type1 == 'flying' || props.type2 == 'flying' ">
      Flying
    </div>
    <div class="badge bg-pink-700 text-white p-2" v-if="props.type1 == 'psychic' || props.type2 == 'psychic' ">
      Psychic
    </div>
    <div class="badge bg-green-500 text-white p-2" v-if="props.type1 == 'bug' || props.type2 == 'bug' ">
      Bug
    </div>
    <div class="badge bg-violet-700 text-white p-2" v-if="props.type1 == 'ghost' || props.type2 == 'ghost' ">
      Ghost
    </div>
    <div class="badge bg-amber-700 text-white p-2" v-if="props.type1 == 'fighting' || props.type2 == 'fighting' ">
      Fighting
    </div>
    <div class="badge bg-slate-500 text-white p-2" v-if="props.type1 == 'dragon' || props.type2 == 'dragon' ">
      Dragon
    </div>
    <div class="badge bg-neutral-400 text-white p-2" v-if="props.type1 == 'normal' || props.type2 == 'normal' ">
      Normal
    </div>
  </div>
</template>
